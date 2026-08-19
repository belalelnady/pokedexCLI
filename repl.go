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

	commands := map[string]cliCommand{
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




	scanner := bufio.NewScanner(os.Stdin)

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

func commandExit() error{
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error{
	fmt.Println("Welcome to the Pokedex!")
	return nil
}

func listCommandsRigistry(){
     
}

func cleanInput(text string) [] string { 

	words := strings.Fields(text)

	for i := range words{
  		words[i] = strings.ToLower(words[i])
	}
	
	return words
}
