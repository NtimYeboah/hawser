package cmd

import (
	"errors"
	"fmt"
)

type Down struct {
	name string
	description string
}

func NewDown() *Down {
	return &Down{
		name: "down",
		description: "pull down development environment",
	}
}

func (d *Down) Name() string {
	return d.name
}

func (d *Down) Description() string {
	return d.description
}

func (d *Down) Execute() (int, error) {
	fmt.Print("Executing down command")
	return 1, errors.New("Executing Down command")
}
