package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var sourceurl string = "https://pokeapi.co/api/v2/location-area/"
var previousurl any = nil

func commandMap(cnf *config) error {
	res, err := http.Get(sourceurl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	list := Locations{}
	err = json.Unmarshal(data, &list)
	if err != nil {
		return err
	}
	names := []string{}
	for _, x := range list.Results {
		names = append(names, x.Name+"\n")
	}
	previousurl = list.Previous
	sourceurl = list.Next
	fmt.Print((names))
	return nil
}

func commandMapb(cnf *config) error {
	if previousurl == nil {
		return errors.New("already on first page")
	}

	res, err := http.Get(previousurl.(string))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	list := Locations{}
	err = json.Unmarshal(data, &list)
	if err != nil {
		return err
	}
	names := []string{}
	for _, x := range list.Results {
		names = append(names, x.Name+"\n")
	}
	previousurl = list.Previous
	sourceurl = list.Next
	fmt.Print((names))
	return nil
}
