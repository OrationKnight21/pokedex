package main

import (
	"fmt"
)

func commandMap(c *config, area ...string) error {
	res, err := c.Client.ListLocationAreas(c.Next)
	if err != nil {
		return err
	}
	for _, place := range res.Results {
		fmt.Printf("%s\n", place.Name)
	}
	if res.Next != nil {
		c.Next = *res.Next
	} else {
		c.Next = ""
	}
	if res.Previous != nil {
		c.Previous = *res.Previous
	} else {
		c.Previous = ""
	}
	return nil
}
func commandMapb(c *config, area ...string) error {
	if c.Previous == "" {
		fmt.Print("you're on the first page\n")
		return nil
	}
	res, err := c.Client.ListLocationAreas(c.Previous)
	if err != nil {
		return err
	}
	for _, place := range res.Results {
		fmt.Printf("%s\n", place.Name)
	}
	if res.Next != nil {
		c.Next = *res.Next
	} else {
		c.Next = ""
	}
	if res.Previous != nil {
		c.Previous = *res.Previous
	} else {
		c.Previous = ""
	}
	return nil
}
