package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("No pokemon in your Pokedex")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for key := range cfg.caughtPokemon {
		fmt.Printf("\t-%s\n", key)
	}

	return nil
}
