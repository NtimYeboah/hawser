package cmd

import (
	"errors"
	"fmt"
)

type Exec struct {
	name string
	description string
}

func NewExec() *Exec { 
	return &Exec{
		name: "exec",
		description: "interact with the application container",
	}
}

func (e *Exec) Name() string {
	return e.name
}

func (e *Exec) Description() string {
	return e.description
}

func (e *Exec) Execute() (int, error) {
	fmt.Println("Executing exec command")
	return 1, errors.New("Executing exec command")
}
