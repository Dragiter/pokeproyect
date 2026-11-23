package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	commands map[string]cliCommand
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays 20 areas names",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 areas names",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	names := []string{}
	splited := strings.Split(text, " ")
	for _, x := range splited {
		y := strings.ToLower(x)
		names = append(names, y)
	}
	return names
}

func startRepl(cnf *config) error {
	scan := bufio.NewScanner(os.Stdin)
	for {
		if scan.Err() != nil {
			break
		}
		fmt.Print("Pokedex > ")
		scan.Scan()
		input := scan.Text()
		cleantext := cleanInput(input)

		cmd, ok := cnf.commands[cleantext[0]]
		if ok {
			err := cmd.callback(cnf)
			if err != nil {
				fmt.Print(err)
			}
		} else {
			fmt.Print("Unknown command")
		}
	}
	return nil
}
