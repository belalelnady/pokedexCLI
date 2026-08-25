package main

import (
	"bufio"
	"fmt"
	"github.com/belalelnady/pokedex/internal/pokecache"
	"github.com/belalelnady/pokedex/internal/pokeapi"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	commands map[string]cliCommand
	Pokedex map[string]pokeapi.Pokemon
	Next     string
	Previous string
	cache    *pokecache.Cache
}

func replMain(conf *config) {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := cleanInput(scanner.Text())

		//app fails on empty string
		if len(input) == 0 {
			continue
		}

		userCommand := input[0]

		var userArgs string
		if len(input) > 1 {
			userArgs = input[1]
		} else {
			userArgs = ""
		}

		// check the command
		command, ok := conf.commands[userCommand]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(conf, userArgs)
		if err != nil {
			fmt.Println(err)
		}
	}

}

// return map of the commands registry
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explores a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Cating a Pokemon by name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspects a Pokemon by name",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays the list of Pokemon in your Pokedex",
			callback:    commandPokedex,
		},
	}

}

func cleanInput(text string) []string {
	low := strings.ToLower(text)
	words := strings.Fields(low)
	return words
}
