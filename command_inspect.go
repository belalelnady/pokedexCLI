package main

import	(
	"fmt"
	"errors"
)

func commandInspect(config *config, pokemonName string) error {
	if pokemonName == "" {
		return errors.New("pokemon name is required")
	}
	pokemon, ok := config.Pokedex[pokemonName]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	// y ou can find a real response  in the pokemon_response.json
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
	return nil
}