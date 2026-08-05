package main

import (
	"errors"
	"fmt"
)

func commandInspect(c *config, pokemonName ...string) (e error) {
	if len(pokemonName) != 1 {
		return errors.New("Enter a pokemon name\n")
	}
	name := pokemonName[0]
	res, ok := c.caughtPokemon[name]
	if ok == false {
		return errors.New("you have not caught that pokemon\n")
	} else {
		fmt.Printf("Name:  %s\n", res.Name)
		fmt.Printf("Height:  %v\n", res.Height)
		fmt.Printf("Weight:  %v\n", res.Weight)
		fmt.Println("Stats:")
		for _, val := range res.Stats {
			fmt.Printf("-%s: %v\n", val.Stat.Name, val.BaseStat)
		}
		fmt.Println("Types:")
		for _, v := range res.Types {
			fmt.Printf("- %s\n", v.Type.Name)
		}
	}
	return nil
}
