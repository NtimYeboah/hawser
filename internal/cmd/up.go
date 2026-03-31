package cmd

import (
	"errors"
	"fmt"
)

type Up struct {
	name string
	description string
}

func NewUp() *Up { 
	return &Up{
		name: "up",
		description: "Start up development environment",
	}
}

func (u *Up) Name() string {
	return u.name
}

func (u *Up) Description() string {
	return u.description
}

func (u *Up) Execute() (int, error) {
	fmt.Println("Executing up command")
	return 1, errors.New("Executing Up command")
}
