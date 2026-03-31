package cmd

import (
	"errors"
	"fmt"
)

type Help struct {
	name string
	description string
}

func NewHelp() *Help {
	return &Help{
		name: "help",
		description: "show this help message",
	}
}

func (h *Help) Name() string {
	return h.name
}

func (h *Help) Description() string {
	return h.description
}

func (h *Help) Execute() (int, error) {
	fmt.Println("Executing help command")
	return 1, errors.New("Executing help command")
}
