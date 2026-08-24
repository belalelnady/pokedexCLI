package pokeapi

import (
	"io"
	"net/http"
	"encoding/json"
	"github.com/belalelnady/pokedex/internal/pokecache"
	"fmt"
)

func GetLocationAreas(url string, c *pokecache.Cache) (LocationArea, error){

	data , err := getData(url , c)
	if err != nil {
		return LocationArea{}, err
	}

	var areas LocationArea

	if err := json.Unmarshal(data, &areas); err != nil {
		return LocationArea{}, err
	}
	return areas, nil
}


func getData(url string, c *pokecache.Cache) ([]byte, error){
	
	if data, ok := c.Get(url) ; ok {
		fmt.Println("CACHE HIT:", url)
		return data, nil
	}

	fmt.Println("CACHE MISS:", url)
	res, err := http.Get(url)
	if err != nil {
	return nil, err
	}	

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	// add to cache
	c.Add(url ,data)

	return data , nil

}