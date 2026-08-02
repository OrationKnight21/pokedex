package main

import (
	"fmt"
)

func commandExplore(c *config, location string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + location
	res, err := c.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s\n", location)
	fmt.Printf("Found Pokemon:\n")
	for _, val := range res.PokemonEncounters {
		fmt.Printf("- %s\n", val.Pokemon.Name)
	}
	return nil
}
