package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/cmccoy10/pokedexcli/internal/pokecache"
)

type RespLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config, args ...string) error {
	if cfg.nextLocationsURL == nil {
		return errors.New("you're on the last page")
	}

	locationsResp, err := fetchLocations(&cfg.cache, *cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationsResp, err := fetchLocations(&cfg.cache, *cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func fetchLocations(cache *pokecache.Cache, url string) (RespLocations, error) {
	// 1. Check cache first (Cache Hit)
	if dat, ok := cache.Get(url); ok {
		locationsResp := RespLocations{}
		err := json.Unmarshal(dat, &locationsResp)
		if err != nil {
			return RespLocations{}, err
		}
		return locationsResp, nil
	}

	// 2. Cache Miss: fetch from network
	res, err := http.Get(url)
	if err != nil {
		return RespLocations{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return RespLocations{}, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return RespLocations{}, err
	}

	// 3. Validate JSON before caching
	locationsResp := RespLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespLocations{}, err
	}

	// 4. Save valid response bytes in cache
	cache.Add(url, dat)

	return locationsResp, nil
}
