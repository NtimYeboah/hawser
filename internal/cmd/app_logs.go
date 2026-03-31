package cmd

import (
	"errors"
	"fmt"
)

type AppLogs struct {
	name string
	description string
}

func NewAppLogs() *AppLogs { 
	return &AppLogs{
		name: "app-logs",
		description: "tail the application logs",
	}
}

func (a *AppLogs) Name() string {
	return a.name
}

func (a *AppLogs) Description() string {
	return a.description
}

func (a *AppLogs) Execute() (int, error) {
	fmt.Println("Executing app-logs command")
	return 1, errors.New("Executing app-logs command")
}
