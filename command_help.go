package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	_, err := fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	if err != nil {
		return err
	}
	for k, v := range getCommands() {
		_, err := fmt.Printf("%v: %v\n", k, v.description)
		if err != nil {
			return err
		}
	}
	return nil
}
