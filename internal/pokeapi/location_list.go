package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocationAreas(pageurl string) (p pokestruct, e error) {
	url := baseURL + "/location-area"
	if pageurl != "" {
		url = pageurl
	}
	if val, ok := c.cache.Get(url); ok {
		locationresp := pokestruct{}
		err := json.Unmarshal(val, &locationresp)
		if err != nil {
			return pokestruct{}, err
		}
		return locationresp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return pokestruct{}, err
	}
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return pokestruct{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return pokestruct{}, err
	}
	var pokestructs pokestruct
	if err := json.Unmarshal(body, &pokestructs); err != nil {
		return pokestruct{}, err
	}
	c.cache.Add(url, body)
	return pokestructs, nil
}
