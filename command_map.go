package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type config struct {
	next     string
	previous string
}

type PokemonResp struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	resp, err := http.Get(cfg.next)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d/n", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Unmarshal the json into the appropriate struct
	var result PokemonResp
	err = json.Unmarshal(body, &result)
	if err != nil {
		return err
	}

	// access and print appropriate data
	cfg.next = result.Next
	if result.Previous == nil {
		cfg.previous = "null"
	} else {
		cfg.previous = *result.Previous
	}

	for _, d := range result.Results {
		fmt.Println(d.Name)
	}

	return nil
}

func commandMapBack(cfg *config) error {
	if cfg.previous == "null" {
		fmt.Println("you're on the first page")
		return nil
	}

	resp, err := http.Get(cfg.previous)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d/n", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Unmarshal the json into the appropriate struct
	var result PokemonResp
	err = json.Unmarshal(body, &result)
	if err != nil {
		return err
	}

	// access and print appropriate data
	cfg.next = result.Next
	if result.Previous == nil {
		cfg.previous = "null"
	} else {
		cfg.previous = *result.Previous
	}

	for _, d := range result.Results {
		fmt.Println(d.Name)
	}

	return nil
}
