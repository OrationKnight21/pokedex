package main

import (
	"errors"
	"fmt"
)

func commandInspect(c *config, pokemonName string) (e error) {
	_, ok := c.caughtPokemon[pokemonName]
	if ok == false {
		return errors.New("you have not caught that pokemon\n")
	} else {
		for _, value := range c.caughtPokemon {
			fmt.Printf("Name:  %s\n", value.Name)
			fmt.Printf("Height:  %v\n", value.Height)
			fmt.Printf("Weight:  %v\n", value.Weight)
			fmt.Println("Stats:")
			for _, val := range value.Stats {
				fmt.Printf("-%s: %v\n", val.Stat.Name, val.BaseStat)
			}
			fmt.Println("Types:")
			for _, v := range value.Types {
				fmt.Printf("- %s\n", v.Type.Name)
			}
		}
	}
	return nil
}
