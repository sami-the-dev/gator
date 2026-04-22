package middleware

import (
	"context"
	"fmt"

	"github.com/sami-the-dev/gator/internal/commands"
	conf "github.com/sami-the-dev/gator/internal/config"
	"github.com/sami-the-dev/gator/internal/database"
)

type HandlerFunction func(s *conf.State, cmd commands.Command, user database.User) error

func MiddlewareLoggedIn(next HandlerFunction) func(s *conf.State, cmd commands.Command) error {

	return func(s *conf.State, cmd commands.Command) error {

		if s.Config.CurrentUserName == "" {

			return fmt.Errorf("you must be logged in")
		}
		// 2. Get user from DB

		user, err := s.Db.GetUser(context.Background(), s.Config.CurrentUserName)
		if err != nil {
			return err
		}
		// 3. Call original handler WITH user
		return next(s, cmd, user)
	}

}
