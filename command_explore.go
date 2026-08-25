package main

import (
	"fmt"
	"github.com/belalelnady/pokedex/internal/pokeapi"
)

func commandExplore(conf *config, location string) error {

	fmt.Println("Exploring " + location + "...")
	locationData , err := pokeapi.GetLocation("https://pokeapi.co/api/v2/location-area/", location, conf.cache)
	if err != nil {
		return err
	}

	for _, pokemon := range locationData.PokemonEncounters {
		fmt.Println("- " + pokemon.Pokemon.Name)
	}
	return nil
}