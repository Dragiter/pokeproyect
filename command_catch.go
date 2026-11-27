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

func commandInspect(cfg *config, arg ...string) error {
	if len(arg) != 1 {
		return errors.New("no pokemon given\n")
	}
	creature, ok := cfg.caughtPokemon[arg[0]]
	if !ok {
		return errors.New("pokemon not in pokedex")
	}
	fmt.Printf("Name: %s\n", creature.Name)
	fmt.Print("Abilities: \n")
	for _, x := range creature.Abilities {
		fmt.Printf("%s\n", x.Ability.Name)
	}
	fmt.Print("Types: \n")
	for _, x := range creature.Types {
		fmt.Printf("%s\n", x.Type.Name)
	}
	fmt.Print("Stats: \n")
	for _, x := range creature.Stats {
		fmt.Printf("%s: %d\n", x.Stat.Name, x.BaseStat)
	}
	return nil
}

func commandPokedex(cfg *config, arg ...string) error {
	fmt.Print("Currently registed:\n")
	for x := range cfg.caughtPokemon {
		fmt.Printf("-%s\n", x)
	}

	return nil
}
