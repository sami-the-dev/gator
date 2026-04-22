package commands

import (
	"fmt"

	"github.com/sami-the-dev/gator/internal/config"
)

type Command struct {
	Name string
	Args []string
}

type Commands map[string]func(*config.State, Command) error

func (c *Commands) Run(s *config.State, cmd Command) error {
	handler, ok := (*c)[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *Commands) Register(name string, handler func(*config.State, Command) error) {
	(*c)[name] = handler
}
