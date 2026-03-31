package cmd

import (
	"errors"
	"fmt"
)

type Setup struct {
	name string
	description string
}

// Feature: setup with a specific php version
func NewSetup() *Setup {
	return &Setup{
		name: "setup",
		description: "setup the development environment for the first time",
	}
}

func (s *Setup) Name() string {
	return s.name
}

func (s *Setup) Description() string {
	return s.description
}

func (s *Setup) Execute() (int, error) {
	fmt.Println("Executing setup command")
	return 1, errors.New("Executing setup command")
}
