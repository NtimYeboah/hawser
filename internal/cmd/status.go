package cmd

import (
	"errors"
	"fmt"
)

type Status struct {
	name string
	description string
}

// Feature: setup with a specific php version
func NewStatus() *Status {
	return &Status{
		name: "status",
		description: "show whether the container is running or not",
	}
}

func (s *Status) Name() string {
	return s.name
}

func (s *Status) Description() string {
	return s.description
}

func (s *Status) Execute() (int, error) {
	fmt.Println("Executing setup command")
	return 1, errors.New("Executing setup command")
}
