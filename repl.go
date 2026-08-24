package main

import (
"github.com/belalelnady/pokedex/internal/pokecache"
"strings"
"fmt"
"bufio"
"os"
)


type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct{
        commands map[string]cliCommand
		Next string
		Previous string
		cache *pokecache.Cache 
}


func replMain(conf *config){

	scanner := bufio.NewScanner(os.Stdin)
	
 	for{
        	fmt.Print("Pokedex > ")
        	scanner.Scan()
        	input := cleanInput(scanner.Text())
        	
		//app fails on empty string	
		if len(input) == 0 {
			continue
		}
		userCommand := input[0]

		// check the command
		command, ok := conf.commands[userCommand]
		if !ok{
			fmt.Println("Unknown command")
			continue
		}

		 err := command.callback(conf)
                 if err != nil {
			fmt.Println("err")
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
       	    }

}


     

func cleanInput(text string) [] string { 
	low := strings.ToLower(text)
	words := strings.Fields(low)
	return words
}
