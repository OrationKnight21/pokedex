package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationAreas(url string) (p pokemonstruct, e error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return pokemonstruct{}, err
	}
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return pokemonstruct{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return pokemonstruct{}, err
	}
	var pokemonstructs pokemonstruct
	if err := json.Unmarshal(body, &pokemonstructs); err != nil {
		return pokemonstruct{}, err
	}
	c.cache.Add(url, body)
	return pokemonstructs, nil
}
