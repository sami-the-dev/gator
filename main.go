package main

import (
	"database/sql"
	"fmt"
	"os"

	cmd "github.com/sami-the-dev/gator/internal/commands"
	con "github.com/sami-the-dev/gator/internal/config"
	hand "github.com/sami-the-dev/gator/internal/handlers"

	"github.com/sami-the-dev/gator/internal/database"
	mid "github.com/sami-the-dev/gator/internal/middleware"

	_ "github.com/lib/pq"
)

func main() {
	config, err := con.Read()
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("postgres", config.DbUrl)
	if err != nil {
		panic(err)
	}
	dbQueries := database.New(db)
	state := &con.State{
		Config: &config,
		Db:     dbQueries,
	}
	commands := make(cmd.Commands)
	commands.Register("login", hand.HandlerLogin)
	commands.Register("register", hand.HandlerRegister)
	commands.Register("reset", hand.HandlerResetDb)
	commands.Register("users", hand.HandlerGetAllUsers)
	commands.Register("agg", hand.HandlerAggregate)
	commands.Register("addfeed", mid.MiddlewareLoggedIn(hand.HandlerAddFeed))
	commands.Register("feeds", hand.HandlerGetAllFeeds)
	commands.Register("follow", mid.MiddlewareLoggedIn(hand.HandlerCreateFeedFollow))
	commands.Register("following", mid.MiddlewareLoggedIn(hand.HandlerGetUserFollows))
	commands.Register("unfollow", mid.MiddlewareLoggedIn(hand.HandlerUnfollow))
	commands.Register("browse", mid.MiddlewareLoggedIn(hand.HandlerBrowse))

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No command provided")
		os.Exit(1)
	}

	command := cmd.Command{
		Name: args[0],
		Args: args[1:],
	}
	err = commands.Run(state, command)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
