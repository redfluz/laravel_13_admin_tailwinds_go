package audit

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	Default  = "default"
	Security = "security"

	userType = `App\Models\User`
)

type Change struct {
	Old any `json:"old"`
	New any `json:"new"`
}

func Created(ctx context.Context, actor, subject *models.User) error {
	return record(ctx, actor, subject, "created", nil, nil)
}

func Updated(ctx context.Context, actor, subject *models.User, changes map[string]Change) error {
	return record(ctx, actor, subject, "updated", changes, nil)
}

func Deleted(ctx context.Context, actor, subject *models.User) error {
	return record(ctx, actor, subject, "deleted", nil, nil)
}

func record(ctx context.Context, actor, subject *models.User, event string, changes map[string]Change, properties map[string]any) error {
	props := map[string]any{"email": subject.Email}
	for key, value := range properties {
		props[key] = value
	}

	activity := newActivity(Default, event, fmt.Sprintf("%s user #%d", titleCase(event), subject.ID), props)
	activity.CauserType = ptr(userType)
	activity.CauserID = ptr(strconv.FormatInt(actor.ID, 10))
	activity.SubjectType = ptr(userType)
	activity.SubjectID = ptr(strconv.FormatInt(subject.ID, 10))

	if len(changes) > 0 {
		values := make(map[string]any, len(changes))
		for name, change := range changes {
			values[name] = map[string]any{"old": change.Old, "new": change.New}
		}
		encoded := db.NewJSON(values)
		activity.AttributeChanges = &encoded
	}

	return model.Create(ctx, &activity)
}

func Exported(ctx context.Context, actor *models.User, total int) error {
	activity := newActivity(Default, "exported", fmt.Sprintf("Exported the user list to PDF (%d rows)", total), map[string]any{
		"total": total,
	})
	activity.CauserType = ptr(userType)
	activity.CauserID = ptr(strconv.FormatInt(actor.ID, 10))

	return model.Create(ctx, &activity)
}

func SignedIn(ctx context.Context, user *models.User, remember bool) error {
	return security(ctx, user, "login", fmt.Sprintf("%s signed in", user.Name), map[string]any{
		"email":    user.Email,
		"remember": remember,
	})
}

func SignedOut(ctx context.Context, user *models.User) error {
	return security(ctx, user, "logout", fmt.Sprintf("%s signed out", user.Name), map[string]any{
		"email": user.Email,
	})
}

func FailedLogin(ctx context.Context, email string) error {
	activity := newActivity(Security, "failed", fmt.Sprintf("Failed sign-in attempt for %s", email), map[string]any{
		"email": email,
	})

	return model.Create(ctx, &activity)
}

func RolesUpdated(ctx context.Context, actor *models.User, changes any) error {
	return grant(ctx, actor, "permissions", "Changed role permissions", map[string]any{
		"changes": changes,
	})
}

func RoleCreated(ctx context.Context, actor *models.User, name string, abilities []string) error {
	return grant(ctx, actor, "created", fmt.Sprintf("Created the %s role", name), map[string]any{
		"role":      name,
		"abilities": abilities,
	})
}

func RoleDeleted(ctx context.Context, actor *models.User, name string, abilities []string) error {
	return grant(ctx, actor, "deleted", fmt.Sprintf("Deleted the %s role", name), map[string]any{
		"role":      name,
		"abilities": abilities,
	})
}

func grant(ctx context.Context, actor *models.User, event, description string, properties map[string]any) error {
	activity := newActivity(Security, event, description, properties)
	activity.CauserType = ptr(userType)
	activity.CauserID = ptr(strconv.FormatInt(actor.ID, 10))

	return model.Create(ctx, &activity)
}

func security(ctx context.Context, user *models.User, event, description string, properties map[string]any) error {
	activity := newActivity(Security, event, description, properties)
	activity.CauserType = ptr(userType)
	activity.CauserID = ptr(strconv.FormatInt(user.ID, 10))

	return model.Create(ctx, &activity)
}

func newActivity(logName, event, description string, properties map[string]any) models.ActivityLog {
	props := db.NewJSON(properties)
	if properties == nil {
		props = db.NewJSON(map[string]any{})
	}

	return models.ActivityLog{
		LogName:     ptr(logName),
		Description: description,
		Event:       ptr(event),
		Properties:  props,
	}
}

func ptr[T any](value T) *T {
	return &value
}

func titleCase(event string) string {
	if event == "" {
		return ""
	}

	return strings.ToUpper(event[:1]) + event[1:]
}
