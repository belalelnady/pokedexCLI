package main

import (
"strings"
"fmt"
"bufio"
"os"
)


func replMain(){
  scanner := bufio.NewScanner(os.Stdin)

  for{
        fmt.Print("Pokedex > ")
        scanner.Scan()
        input := cleanInput(scanner.Text())
        firstWord := input[0]
	fmt.Println("Your command was:",firstWord)
  }

}



func cleanInput(text string) [] string { 

	words := strings.Fields(text)

	for i := range words{
  		words[i] = strings.ToLower(words[i])
	}
	
	return words
}
