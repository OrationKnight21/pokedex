package main

import (
	"fmt"
)

func commandHelp(c *config, area ...string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage: \n")
	for key, value := range getcommands() {
		fmt.Printf("%s: %s \n", key, value.description)
	}
	return nil
}
