# Pokédex CLI

A Pokédex built as a command-line REPL in Go. Explore location areas, catch Pokémon and view their stats.

## How It Works

- Location and Pokémon data comes from [PokéAPI](https://pokeapi.co/).
- API responses are cached in memory and removed after a set interval, which speeds up repeat requests.
- Your Pokédex resets when you exit.

## Requirements

- [Go](https://go.dev/dl/) installed

## How to Run

```bash
git clone https://github.com/OrationKnight21/pokedex.git
cd pokedex
go run .
```

## Commands

| Command | Description |
|---|---|
| `help` | Display the help message |
| `map` | Show the next page of location areas |
| `mapb` | Show the previous page of location areas |
| `explore <area>` | List the Pokémon that spawn in an area |
| `catch <pokemon>` | Try to catch a Pokémon and store it |
| `inspect <pokemon>` | Show the stats of a caught Pokémon |
| `pokedex` | List the Pokémon you have caught |
| `exit` | Exit the Pokédex |

## Example

```
Pokedex > map
Pokedex > explore <area>
Pokedex > catch pikachu
Pokedex > inspect pikachu
```