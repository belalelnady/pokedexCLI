package main

import (
	pokeapi "github.com/belalelnady/pokedex/internal/pokeapi"
	"fmt"
)

func commandMap(conf *config) error {
	url := conf.Next
	if url == "" {
		fmt.Println("you're on the first page")
		url ="https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	}

	res , err := pokeapi.GetLocationAreas(url, conf.cache)
	if err != nil{
		return err
	}


	
	conf.Next = res.Next
	if res.Previous != nil{
		
		conf.Previous = *res.Previous
	}else{ 
		conf.Previous = ""
	}

	for _, v := range res.Results {
		fmt.Println(v.Name)
	}
	
	return nil
}



func commandMapb(conf *config) error {
	url := conf.Previous
	if url == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	res , err := pokeapi.GetLocationAreas(url, conf.cache)
	if err != nil{
		return err
	}
	
	conf.Next = res.Next
	if res.Previous != nil{
		// 
		conf.Previous = *res.Previous
	}else{ 
		conf.Previous = ""
	}

	for _, v := range res.Results {
		fmt.Println(v.Name)
	}
	
	return nil
}