package main

import (
	"errors"
	"fmt"
)

func commandPokedex(c *config, name ...string) (e error) {
	if len(c.caughtPokemon) == 0 {
		return errors.New("There are no pokemons registered\n")
	}
	fmt.Printf("Your Pokedex:\n")
	for _, v := range c.caughtPokemon {
		fmt.Printf("- %s\n", v.Name)
	}
	return nil
}
