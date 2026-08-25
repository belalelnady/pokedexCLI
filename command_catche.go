package main

import (	
	"fmt"
	"github.com/belalelnady/pokedex/internal/pokeapi"
	"math/rand"
)

func commandCatch(conf *config, pokemonName string) error {
	fmt.Println("Throwing a Pokeball at " + pokemonName + "...")
	pokemonData , err := pokeapi.GetPokemon("https://pokeapi.co/api/v2/pokemon/" ,pokemonName, conf.cache)
	if err != nil {
		return err
	}

	chance := rand.Intn(pokemonData.BaseExperience)
	if chance >  (pokemonData.BaseExperience / 2) {
		fmt.Println(pokemonName +" escaped!")
	} else {
		fmt.Println(pokemonName +" was caught!")
		conf.Pokedex[pokemonName] = pokemonData
	}
	return nil
}