package main

import (
	"github.com/belalelnady/pokedex/internal/pokecache"
	"github.com/belalelnady/pokedex/internal/pokeapi"
	"time"
)

func main() {

	conf := &config{
		commands: getCommands(),
		Next:     "",
		Previous: "",
		cache:    pokecache.NewCache(20 * time.Second),
		Pokedex: make(map[string]pokeapi.Pokemon),
	}

	replMain(conf)
}
