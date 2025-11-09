package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemonName := args[0]

	pokemon, ok := cfg.caughtPokemon[pokemonName]
	if !ok {
		fmt.Printf("You have not caught %s, yet\n", pokemonName)
		return nil
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", pokemon.Name, pokemon.Height, pokemon.Weight)
	fmt.Println("Stats:")
	fmt.Printf(
		"\t-hp: %d\n\t-attack: %d\n\t-defense: %d\n\t-special-attack: %d\n\t-special-defense: %d\n\t-speed: %d",
		pokemon.Stats[0].BaseStat, pokemon.Stats[1].BaseStat, pokemon.Stats[2].BaseStat, pokemon.Stats[3].BaseStat, pokemon.Stats[4].BaseStat, pokemon.Stats[5].BaseStat,
	)
	fmt.Println("Types:")

	for _, t := range pokemon.Types {
		fmt.Printf("\t-%s\n", t.Type.Name)
	}

	return nil
}
