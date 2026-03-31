package cmd

import (
	"errors"
	"fmt"
)

type Rebuild struct {
	name string
	description string
}

// Feature: Rebuild with php version
func NewRebuild() *Rebuild { 
	return &Rebuild{
		name: "rebuild",
		description: "pull down the development environment and rebuild with no cache",
	}
}

func (r *Rebuild) Name() string {
	return r.name
}

func (r *Rebuild) Description() string {
	return r.description
}

func (r *Rebuild) Execute() (int, error) {
	fmt.Println("Executing rebuild command")
	return 1, errors.New("Executing rebuild command")
}
