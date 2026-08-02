package main

import (
	"time"

	"github.com/OrationKnight21/pokedex/internal/pokeapi"
)

func main() {
	c := config{
		Client:        pokeapi.NewClient(time.Minute*3, time.Minute*3),
		caughtPokemon: make(map[string]pokeapi.PokemonCatch),
	}
	startRepl(&c)
}
