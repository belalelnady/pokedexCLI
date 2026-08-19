package main

import (
"fmt"
)

func commandHelp(conf *config) error{
        fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	
	// list all commands
	for _, cmd := range conf.commands  {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	fmt.Println()
        return nil
}
