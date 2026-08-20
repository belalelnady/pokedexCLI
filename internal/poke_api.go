package pokeapi

import (
	"io"
	"net/http"
	"encoding/json"
	
)

func GetLocationAreas(url string) (LocationArea, error){
	res, err := http.Get(url)

	if err != nil {
		return LocationArea{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}

	var areas LocationArea

	if err := json.Unmarshal(data, &areas); err != nil {
		return LocationArea{}, err
	}
	return areas, nil
}
