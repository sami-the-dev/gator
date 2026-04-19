package main

import (
	"fmt"

	"github.com/sami-the-dev/gator/internal/config"
)

func main() {
	config, err := config.Read()
	if err != nil {
		panic(err)
	}
	config.SetUser("sami")
	fmt.Println(config.DbUrl)
	fmt.Println(config.CurrentUserName)
}