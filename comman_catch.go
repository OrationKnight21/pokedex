package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(c *config, pokemonName string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName
	res, err := c.Client.CatchPokemon(url)
	if err != nil {
		return err
	}
	roll := rand.Intn(res.BaseExperience)
	someThreshold := 50
	if roll > someThreshold {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}
	fmt.Printf("%s was caught!\n", pokemonName)
	c.caughtPokemon[res.Name] = res
	return nil
}
