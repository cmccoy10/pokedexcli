package main

import (
	"time"

	"github.com/cmccoy10/pokedexcli/internal/pokecache"
)

func main() {
	firstPage := "https://pokeapi.co/api/v2/location-area"
	cfg := &config{
		cache:            pokecache.NewCache(5 * time.Minute),
		nextLocationsURL: &firstPage,
		caughtPokemon:    map[string]Pokemon{},
		commands:         getCommands(),
	}

	startRepl(cfg)
}
