package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) CatchPokemon(url string) (p PokemonCatch, e error) {
	if val, ok := c.cache.Get(url); ok {
		pokemoncatchs := PokemonCatch{}
		err := json.Unmarshal(val, &pokemoncatchs)
		if err != nil {
			return PokemonCatch{}, err
		}
		return pokemoncatchs, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonCatch{}, err
	}
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return PokemonCatch{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonCatch{}, err
	}
	pokemoncatchs := PokemonCatch{}
	if err := json.Unmarshal(body, &pokemoncatchs); err != nil {
		return PokemonCatch{}, err
	}
	c.cache.Add(url, body)
	return pokemoncatchs, nil
}
