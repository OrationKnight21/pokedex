package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/OrationKnight21/pokedex/internal/pokeapi"
)

type config struct {
	Next          string
	Previous      string
	Client        pokeapi.Client
	caughtPokemon map[string]pokeapi.PokemonCatch
}
type cliCommand struct {
	name        string
	description string
	callback    func(c *config, area ...string) error
}

func startRepl(c *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex >")
		if scanner.Scan() {
			input := scanner.Text()
			s := cleanInput(input)
			if len(s) == 0 {
				continue
			}
			command, ok := getcommands()[s[0]]
			if ok {
				if len(s) == 1 {
					err := command.callback(c, "")
					if err != nil {
						fmt.Print(err)
					}
				} else {
					err := command.callback(c, s[1])
					if err != nil {
						fmt.Print(err)
					}
				}

			} else {
				fmt.Print("Unknown command\n")
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Println("input error:", err)
		}
	}
}
func getcommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapback",
			description: "Displays the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays the pokemon which spawn in the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catches the pokemon if possible and stores it.",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Takes the name of the pokemon and prints the stats of it",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints the pokemon you have caught",
			callback:    commandPokedex,
		},
	}
}
func cleanInput(text string) []string {
	new_text := strings.ToLower(text)
	var completeString []string
	completeString = strings.Fields(new_text)
	return completeString
}
