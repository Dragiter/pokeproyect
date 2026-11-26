package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, arg ...string) error {
	if len(arg) != 1 {
		return errors.New("no pokemon given\n")
	}
	pokemon := arg[0]
	creature, err := cfg.pokeapiClient.GetPokemon(pokemon)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)

	roll := rand.Intn(1000)
	if roll > creature.BaseExperience {
		fmt.Printf("%s was caught!\n", creature.Name)
		cfg.caughtPokemon[creature.Name] = creature
	} else {
		fmt.Printf("%s escaped!\n", creature.Name)
	}

	return nil
}
