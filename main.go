package main

import (
"fmt"
"bufio"
"os"
)


func main(){
  scanner := bufio.NewScanner(os.Stdin)
  
  for{
	fmt.Print("Pokedex > ")
	scanner.Scan()
	input := cleanInput(scanner.Text())
	firstWord := input[0]
	fmt.Println("Your command was:", firstWord)
  }

}
