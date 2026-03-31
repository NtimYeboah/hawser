package cmd

import (
	"errors"
	"fmt"
)

type NginxLogs struct {
	name string
	description string
}

func NewNginxLogs() *NginxLogs { 
	return &NginxLogs{
		name: "nginx-logs",
		description: "tail the nginx logs",
	}
}

func (n *NginxLogs) Name() string {
	return n.name
}

func (n *NginxLogs) Description() string {
	return n.description
}

func (n *NginxLogs) Execute() (int, error) {
	fmt.Println("Executing nginx-logs command")
	return 1, errors.New("Executing nginx-logs command")
}
