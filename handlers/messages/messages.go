package messages

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RecentUser struct {
	User        models.User  `json:"user"`
	UnreadCount int          `json:"unread_count"`
	LastMessage *LastMessage `json:"last_message"`
}

type LastMessage struct {
	Message        *string   `json:"message"`
	AttachmentType *string   `json:"attachment_type"`
	CreatedAt      time.Time `json:"created_at"`
}

type SendForm struct {
	Message    *string               `json:"message"`
	Attachment *multipart.FileHeader `json:"attachment"`
	ParentID   *int64                `json:"parent_id"`
}

func (f *SendForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Max(5000)),
		rule.Field(&f.ParentID, rule.Exists("messages", "id")),
	)
}

type DeleteForm struct {
	Mode string `json:"mode"`
}

func (f *DeleteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.Required, rule.In("me", "everyone")),
	)
}

func Index(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	recentUsers, err := buildRecentUsers(r, authID)
	if err != nil {
		return web.Fail(err)
	}

	allUsers, err := model.Query[models.User]().WhereNe("id", authID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messages/Index", inertia.Props{
		"recent_users": recentUsers,
		"all_users":    allUsers,
	})
}

func Show(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.Message]().
		WhereEq("sender_id", user.ID).
		WhereEq("receiver_id", authID).
		WhereEq("is_read", false).
		Update(r, db.Values{"is_read": true})
	if err != nil {
		return web.Fail(err)
	}

	messages, err := buildConversationMessages(r, authID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	recentUsers, err := buildRecentUsers(r, authID)
	if err != nil {
		return web.Fail(err)
	}

	allUsers, err := model.Query[models.User]().WhereNe("id", authID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messages/Show", inertia.Props{
		"contact":      user,
		"messages":     messages,
		"recent_users": recentUsers,
		"all_users":    allUsers,
	})
}

func Send(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SendForm]()
	if err != nil {
		return web.Fail(err)
	}

	if (form.Message == nil || strings.TrimSpace(*form.Message) == "") && form.Attachment == nil {
		return web.JSON(map[string]any{
			"message": map[string]any{"message": []string{"Either a message or an attachment is required."}},
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	var attachmentPath, attachmentType, originalName *string

	if form.Attachment != nil {
		path, aType, orig, err := storeAttachment(form.Attachment)
		if err != nil {
			return web.Fail(err)
		}
		attachmentPath = path
		attachmentType = aType
		originalName = orig
	}

	msg := models.Message{
		SenderID:       authID,
		ReceiverID:     user.ID,
		ParentID:       form.ParentID,
		Message:        form.Message,
		Attachment:     attachmentPath,
		AttachmentType: attachmentType,
		OriginalName:   originalName,
	}
	if err := model.Create(r, &msg); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &msg, "sender", "parent"); err != nil {
		return web.Fail(err)
	}

	if msg.Parent != nil {
		if err := model.Load(r, msg.Parent, "sender"); err != nil {
			return web.Fail(err)
		}
	}

	if err := event.Dispatch(r, MessageSent{Message: msg}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"status":  "success",
		"message": msg,
	})
}

func MarkAsRead(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.Message]().
		WhereEq("sender_id", user.ID).
		WhereEq("receiver_id", authID).
		WhereEq("is_read", false).
		Update(r, db.Values{"is_read": true})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"status": "success"})
}

func Destroy(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	msg, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DeleteForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Mode == "me" {
		if msg.SenderID != authID && msg.ReceiverID != authID {
			return web.JSON(map[string]any{"status": "error", "message": "Unauthorized"}).
				WithStatus(http.StatusForbidden)
		}

		deletion := models.MessageDeletion{
			MessageID: msg.ID,
			UserID:    authID,
		}
		if err := model.Create(r, &deletion); err != nil {
			return web.Fail(err)
		}
	} else {
		if msg.SenderID != authID {
			return web.JSON(map[string]any{"status": "error", "message": "Unauthorized"}).
				WithStatus(http.StatusForbidden)
		}

		if msg.Attachment != nil {
			_ = os.Remove(filepath.Join("storage", "app", "public", *msg.Attachment))
		}

		if err := model.Delete(r, &msg); err != nil {
			return web.Fail(err)
		}
	}

	if err := event.Dispatch(r, MessageDeleted{
		MessageID:  msg.ID,
		SenderID:   msg.SenderID,
		ReceiverID: msg.ReceiverID,
		Mode:       form.Mode,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"status":     "success",
		"mode":       form.Mode,
		"message_id": msg.ID,
	})
}

func DestroyConversation(r *web.Request) *web.Response {
	authID := r.User[models.User]().ID

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	messages, err := model.Query[models.Message]().
		WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereEq("sender_id", authID).WhereEq("receiver_id", user.ID)
		}).
		OrWhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereEq("sender_id", user.ID).WhereEq("receiver_id", authID)
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	for i := range messages {
		if messages[i].Attachment != nil {
			_ = os.Remove(filepath.Join("storage", "app", "public", *messages[i].Attachment))
		}
		if err := model.Delete(r, &messages[i]); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/messages").With("status", "Conversation deleted.")
}

func buildRecentUsers(r *web.Request, authID int64) ([]RecentUser, error) {
	incomingIDs, err := model.Query[models.Message]().WhereEq("receiver_id", authID).Pluck[int64](r, "sender_id")
	if err != nil {
		return nil, err
	}
	outgoingIDs, err := model.Query[models.Message]().WhereEq("sender_id", authID).Pluck[int64](r, "receiver_id")
	if err != nil {
		return nil, err
	}

	seen := map[int64]bool{}
	var userIDs []int64
	for _, id := range append(incomingIDs, outgoingIDs...) {
		if !seen[id] {
			seen[id] = true
			userIDs = append(userIDs, id)
		}
	}

	if len(userIDs) == 0 {
		return []RecentUser{}, nil
	}

	users, err := model.Query[models.User]().WhereIn("id", userIDs).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	result := make([]RecentUser, len(users))
	for i, u := range users {
		unreadCount, err := model.Query[models.Message]().
			WhereEq("sender_id", u.ID).
			WhereEq("receiver_id", authID).
			WhereEq("is_read", false).
			Count(r)
		if err != nil {
			return nil, err
		}

		lastMsgs, err := model.Query[models.Message]().
			WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
				return q.WhereEq("sender_id", authID).WhereEq("receiver_id", u.ID)
			}).
			OrWhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
				return q.WhereEq("sender_id", u.ID).WhereEq("receiver_id", authID)
			}).
			OrderByDesc("created_at").
			Limit(1).
			Get(r)
		if err != nil {
			return nil, err
		}

		var lm *LastMessage
		if len(lastMsgs) > 0 {
			lm = &LastMessage{
				Message:        lastMsgs[0].Message,
				AttachmentType: lastMsgs[0].AttachmentType,
				CreatedAt:      lastMsgs[0].CreatedAt,
			}
		}

		result[i] = RecentUser{
			User:        u,
			UnreadCount: unreadCount,
			LastMessage: lm,
		}
	}

	return result, nil
}

func buildConversationMessages(r *web.Request, authID, otherUserID int64) ([]models.Message, error) {
	messages, err := model.Query[models.Message]().
		WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereEq("sender_id", authID).WhereEq("receiver_id", otherUserID)
		}).
		OrWhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereEq("sender_id", otherUserID).WhereEq("receiver_id", authID)
		}).
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return nil, err
	}

	for i := range messages {
		if err := model.Load(r, &messages[i], "sender", "parent"); err != nil {
			return nil, err
		}
		if messages[i].Parent != nil {
			if err := model.Load(r, messages[i].Parent, "sender"); err != nil {
				return nil, err
			}
		}
	}

	return messages, nil
}

func storeAttachment(fh *multipart.FileHeader) (path, aType, originalName *string, err error) {
	file, err := fh.Open()
	if err != nil {
		return nil, nil, nil, err
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	imageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"}
	typeValue := "document"
	for _, ie := range imageExtensions {
		if ext == ie {
			typeValue = "image"
			break
		}
	}

	dir := filepath.Join("storage", "app", "public", "attachments")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, nil, nil, err
	}

	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fh.Filename)
	fullPath := filepath.Join(dir, filename)
	dest, err := os.Create(fullPath)
	if err != nil {
		return nil, nil, nil, err
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		return nil, nil, nil, err
	}

	relPath := "attachments/" + filename
	return &relPath, &typeValue, &fh.Filename, nil
}

type MessageSent struct {
	Message models.Message `json:"message"`
}

func (e MessageSent) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("chat.%d", e.Message.ReceiverID)),
		broadcast.Private(fmt.Sprintf("chat.%d", e.Message.SenderID)),
	}
}

func (e MessageSent) BroadcastAs() string { return "MessageSent" }
func (e MessageSent) BroadcastNow() bool  { return true }

type MessageDeleted struct {
	MessageID  int64  `json:"message_id"`
	SenderID   int64  `json:"sender_id"`
	ReceiverID int64  `json:"receiver_id"`
	Mode       string `json:"mode"`
}

func (e MessageDeleted) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("chat.%d", e.SenderID)),
		broadcast.Private(fmt.Sprintf("chat.%d", e.ReceiverID)),
	}
}

func (e MessageDeleted) BroadcastAs() string { return "MessageDeleted" }
func (e MessageDeleted) BroadcastNow() bool  { return true }
