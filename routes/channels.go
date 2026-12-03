package routes

import (
	"fmt"
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {

	channel.Private("chat.{userId}", func(r *web.Request) (bool, error) {
		authID := r.User[models.User]().ID
		userID, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
		if err != nil {
			return false, fmt.Errorf("channels: invalid user ID: %w", err)
		}

		return authID == userID, nil
	})
}
