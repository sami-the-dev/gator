package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/sami-the-dev/gator/internal/config"
	"github.com/sami-the-dev/gator/internal/database"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

type state struct {
	Config *config.Config
	db     *database.Queries
}

type command struct {
	Name string
	Args []string
}

type commands map[string]func(*state, command) error

func (c *commands) run(s *state, cmd command) error {
	handler, ok := (*c)[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, handler func(*state, command) error) {
	(*c)[name] = handler
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		fmt.Printf("expected 1 argument the username")
		os.Exit(1)
	}
	username := cmd.Args[0]
	user, err := s.db.GetUser(context.Background(), username)
	if err == sql.ErrNoRows {
		os.Exit(1)
		return err
	}
	userSetErr := s.Config.SetUser(user.Name)
	if userSetErr != nil {
		return err
	}
	fmt.Println("User set to", cmd.Args[0])

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		fmt.Printf("expected 1 argument the username")
		os.Exit(1)
	}
	name := cmd.Args[0]
	newId := uuid.New()
	newUser := database.CreateUserParams{
		ID: uuid.NullUUID{
			UUID:  newId,
			Valid: true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}
	user, err := s.db.CreateUser(context.Background(), newUser)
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

func handlerResetDb(s *state, cmd command) error {
	err := s.db.DeleteAllusers(context.Background())
	if err != nil {
		os.Exit(1)
		return err
	}
	fmt.Print("users data deleted successfully")
	return nil
}

func handlerGetAllUsers(s *state, cmd command) error {
	allUsers, err := s.db.GetAllUsers(context.Background())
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

func main() {
	config, err := config.Read()
	if err != nil {
		panic(err)
	}
	db, err := sql.Open("postgres", config.DbUrl)
	if err != nil {
		panic(err)
	}
	dbQueries := database.New(db)
	state := &state{
		Config: &config,
		db:     dbQueries,
	}
	commands := make(commands)
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerResetDb)
	commands.register("users", handlerGetAllUsers)

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No command provided")
		os.Exit(1)
	}
	cmd := command{
		Name: args[0],
		Args: args[1:],
	}
	err = commands.run(state, cmd)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
