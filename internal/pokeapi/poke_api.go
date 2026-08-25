package pokeapi

import (
	"io"
	"net/http"
	"encoding/json"
	"github.com/belalelnady/pokedex/internal/pokecache"
	"errors"
	"fmt"
)

func GetLocationAreas(url string, c *pokecache.Cache) (LocationAreas, error){

	data , err := getData(url , c)
	if err != nil {
		return LocationAreas{}, err
	}

	var areas LocationAreas

	if err := json.Unmarshal(data, &areas); err != nil {
		return LocationAreas{}, err
	}
	return areas, nil
}


func GetLocation(url string, locationName string, c *pokecache.Cache) (Location, error){

	if locationName == "" {
		return Location{}, errors.New("location name is required")
	}

	url = fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", locationName)

	data , err := getData(url , c)
	if err != nil {
		return Location{}, err
	}

	var location Location

	if err := json.Unmarshal(data, &location); err != nil {
		return Location{}, err
	}
	return location, nil
}

func getData(url string, c *pokecache.Cache) ([]byte, error){
	
	if data, ok := c.Get(url) ; ok {
		return data, nil
	}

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