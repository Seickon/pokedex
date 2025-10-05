package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/seickon/pokedex/repl"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    help,
		},
		"map": {
			name:        "map",
			description: "Displays 20 locations",
			callback:    mapn,
		},
		"mapb": {
			name:        "mapb",
			description: "Displas previus 20 locations",
			callback:    mapb,
		},
	}
}

func help(config *Config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, com := range getCommands() {
		fmt.Println(com.name + ": " + com.description)
	}
	return nil
}

func commandExit(config *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

type Config struct {
	Next     *string
	Previous *string
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Response struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

func mapn(config *Config) error {
	url := *config.Next

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	gres := Response{}
	err = json.Unmarshal(body, &gres)
	if err != nil {
		return err
	}

	config.Next = gres.Next
	config.Previous = gres.Previous

	for _, loc := range gres.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func mapb(config *Config) error {
	if config.Previous == nil {
		println("you're on the first page")
		return nil
	}

	url := *config.Previous

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	gres := Response{}
	err = json.Unmarshal(body, &gres)
	if err != nil {
		return err
	}

	config.Next = gres.Next
	config.Previous = gres.Previous

	for _, loc := range gres.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	api := "https://pokeapi.co/api/v2/location-area"
	config := Config{Next: &api}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		clean := repl.CleanInput(scanner.Text())
		com, ok := getCommands()[clean[0]]
		if !ok {
			fmt.Println("Unknown command.")
			return
		}
		err := com.callback(&config)
		if err != nil {
			fmt.Println(err)
		} else {
			continue
		}
	}
}

/*
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := repl.CleanInput(input)
		fmt.Printf("Your command was: %v\n", clean[0])
	}
*/
