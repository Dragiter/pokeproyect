package main

import (
	"fmt"
	"os"
)

func commandExit(cnf *config, arg ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
