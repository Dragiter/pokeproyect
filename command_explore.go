package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, area ...string) error {
	if len(area) != 1 {
		return errors.New("no area given\n")
	}

	location, err := cfg.pokeapiClient.GetLocation(area[0])
	if err != nil {
		return err
	}
	fmt.Printf("Searching in %s...\n", location.Name)
	for _, x := range location.PokemonEncounters {
		fmt.Printf("%s\n", x.Pokemon.Name)
	}
	return nil
}
