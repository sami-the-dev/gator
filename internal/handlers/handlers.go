package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/sami-the-dev/gator/internal/commands"
	conf "github.com/sami-the-dev/gator/internal/config"
	"github.com/sami-the-dev/gator/internal/rss"

	"github.com/sami-the-dev/gator/internal/database"
)

func HandlerLogin(s *conf.State, cmd commands.Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("expected 1 argument the username")
	}
	username := cmd.Args[0]
	user, err := s.Db.GetUser(context.Background(), username)
	if err == sql.ErrNoRows {
		return fmt.Errorf("user not found")
	}
	userSetErr := s.Config.SetUser(user.Name)
	if userSetErr != nil {
		return err
	}
	fmt.Println("User set to", cmd.Args[0])

	return nil
}

func HandlerRegister(s *conf.State, cmd commands.Command) error {
	if len(cmd.Args) != 1 {
		fmt.Printf("expected 1 argument the username")
		os.Exit(1)
	}
	name := cmd.Args[0]
	newId := uuid.New()
	newUser := database.CreateUserParams{
		ID:        newId,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}
	user, err := s.Db.CreateUser(context.Background(), newUser)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				fmt.Println("User already exists")
				os.Exit(1)
			}
		}

		return err
	}
	s.Config.SetUser(name)
	fmt.Print("user was created", user)
	return nil
}

func HandlerResetDb(s *conf.State, cmd commands.Command) error {
	err := s.Db.DeleteAllusers(context.Background())
	if err != nil {
		return err
	}
	fmt.Print("users data deleted successfully")
	return nil
}

func HandlerGetAllUsers(s *conf.State, cmd commands.Command) error {
	allUsers, err := s.Db.GetAllUsers(context.Background())
	currentUserName := s.Config.CurrentUserName
	for i, user := range allUsers {
		if user.Name == currentUserName {
			allUsers[i].Name = currentUserName + " (current)"
		}
		fmt.Print("* ", allUsers[i].Name, "\n")
	}
	if err != nil {
		return err
	}
	return nil
}

func HandlerAggregate(s *conf.State, cmd commands.Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("expected 1 argument: time_between_reqs")
	}
	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		err := rss.ScrapeFeeds(s)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
	}

}

func HandlerAddFeed(s *conf.State, cmd commands.Command, user database.User) error {
	if len(cmd.Args) != 2 {
		fmt.Printf("expected 2 argument the 'name' of the feed and the 'url' of the feed.")
		os.Exit(1)
	}
	feedName := cmd.Args[0]
	feedurl := cmd.Args[1]

	// add new feed
	feed := database.CreateFeedParams{
		ID:        uuid.New(),
		Name:      feedName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Url:       feedurl,
		UserID:    user.ID,
	}
	createdFeed, err := s.Db.CreateFeed(context.Background(), feed)
	if err != nil {
		return err
	}
	feedFollow := database.CreateFeedFollowParams{
		ID:     uuid.New(),
		FeedID: createdFeed.ID,
		UserID: user.ID,
	}

	_, feedErr := s.Db.CreateFeedFollow(context.Background(), feedFollow)
	if feedErr != nil {
		return feedErr
	}
	fmt.Print(createdFeed)

	return nil

}

func HandlerGetAllFeeds(s *conf.State, cmd commands.Command) error {
	allFeeds, err := s.Db.GetAllFeeds(context.Background())

	if err != nil {
		return err
	}

	fmt.Println(allFeeds)
	return nil

}

func HandlerCreateFeedFollow(s *conf.State, cmd commands.Command, user database.User) error {
	feedUrl := cmd.Args[0]

	feed, err := s.Db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return err
	}

	feedId := feed.ID
	follow := database.CreateFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feedId,
	}
	feedFollow, err := s.Db.CreateFeedFollow(context.Background(), follow)
	fmt.Printf("feed: %s, username:%s", feedFollow.FeedName, feedFollow.UserName)
	return nil
}

func HandlerGetUserFollows(s *conf.State, cmd commands.Command, user database.User) error {

	loggedInUserFollows, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, follow := range loggedInUserFollows {
		fmt.Println(follow.FeedName)
	}
	return nil
}

func HandlerUnfollow(s *conf.State, cmd commands.Command, user database.User) error {

	feedUrl := cmd.Args[0]
	feed, err := s.Db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return err
	}
	payload := database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	unFollowError := s.Db.UnfollowFeed(context.Background(), payload)
	if unFollowError != nil {
		return unFollowError
	}

	return nil
}

func HandlerBrowse(s *conf.State, cmd commands.Command, user database.User) error {

	var limit int32 = 2 // default

	if len(cmd.Args) > 0 {

		n, err := strconv.Atoi(cmd.Args[0])

		if err != nil {

			return err

		}

		limit = int32(n)

	}

	payload := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.Db.GetPostsForUser(context.Background(), payload)

	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post)
	}

	return nil

}
