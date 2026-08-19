package main

import (
"strings"
"fmt"
"bufio"
"os"
)


type cliCommand struct {
	name        string
	description string
	callback    func() error
}


func replMain(){

	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	
 	for{
        	fmt.Print("Pokedex > ")
        	scanner.Scan()
        	input := cleanInput(scanner.Text())
        	userCommand := input[0]

		// check the command
		if _, ok := commands[userCommand] ; ok{
			err := commands[userCommand].callback()
			if err != nil {fmt.Println("err")}
		}else{
			fmt.Println("Unknown command")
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
       	    }

}


     

func cleanInput(text string) [] string { 
	low := strings.ToLower(text)
	words := strings.Fields(low)
	return words
}
