package main

import (
	"github.com/belalelnady/pokedex/internal/pokecache"
	"time"
)

func main(){

   conf := &config{
	   commands : getCommands(),
	   Next : "" ,
	   Previous : "", 
	   cache : pokecache.NewCache(5 * time.Second),
	}




   replMain(conf)
}
