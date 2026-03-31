package cmd

import (
	"fmt"
	"os"
	"flag"
	"slices"
)

func Run() {
	flag.Parse()
	args := flag.Args()

	isValid, err := validate(args)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if isValid {
		command := args[0]

		commands := map[string]Command{
			"app-logs": NewAppLogs(),
			"down": NewDown(),
			"exec": NewExec(),
			"help": NewHelp(),
			"nginx-logs": NewNginxLogs(),
			"rebuild": NewRebuild(),
			"setup": NewSetup(),
			"status": NewStatus(),
			"up": NewUp(),
		}

		cmd, found := commands[command]

		if !found {
			fmt.Printf("Command is not supported [%s]", command)
			return
		}

		cmd.Execute()
	}
}

func validate(args []string) (bool, error) {
	var commands = []string{"app-logs", "down", "exec", "help", "nginx-logs", "rebuild", "setup", "status", "up"}

	if len(args) > 1 {
		return false, fmt.Errorf("Unexpected number of arguments")
	}

	command := args[0]

	if !slices.Contains(commands, command) {
		return false, fmt.Errorf("Command is not supported [%s]", command)
	}

	return true, nil
}
