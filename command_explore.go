package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/cmccoy10/pokedexcli/internal/pokecache"
)

type RespLocation struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	name := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + name

	location, err := fetchLocation(&cfg.cache, url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", location.Name)
	fmt.Println("Found Pokemon:")
	for _, enc := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}

func fetchLocation(cache *pokecache.Cache, url string) (RespLocation, error) {
	if data, ok := cache.Get(url); ok {
		locationResp := RespLocation{}
		err := json.Unmarshal(data, &locationResp)
		if err != nil {
			return RespLocation{}, err
		}
		return locationResp, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return RespLocation{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return RespLocation{}, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return RespLocation{}, err
	}

	locationResp := RespLocation{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return RespLocation{}, err
	}

	cache.Add(url, dat)

	return locationResp, nil
}
