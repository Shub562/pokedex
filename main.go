package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
    "github.com/Shub562/pokedexcli/internal/pokecache"
)

type config struct {
	next  *string
	prev  *string
	cache *pokecache.Cache
	pokemon map[string]PokemonResponse
	locationName string
	pokemonName string
}

type LocationArea struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

type LocationAreasResponse struct {
    Count    int            `json:"count"`
    Next     *string        `json:"next"`
    Previous *string        `json:"previous"`
    Results  []LocationArea `json:"results"`
}

type LocationAreaDetailResponse struct {
    EncounterMethodRates []EncounterMethodRate `json:"encounter_method_rates"`
    GameIndex            int                   `json:"game_index"`
    ID                   int                   `json:"id"`
    Location             NamedResource         `json:"location"`
    Name                 string                `json:"name"`
    Names                []Name                `json:"names"`
    PokemonEncounters    []PokemonEncounter    `json:"pokemon_encounters"`
}

type EncounterMethodRate struct {
    EncounterMethod NamedResource   `json:"encounter_method"`
    VersionDetails  []VersionDetail `json:"version_details"`
}

type VersionDetail struct {
    Rate    int           `json:"rate"`
    Version NamedResource `json:"version"`
}

type Name struct {
    Language NamedResource `json:"language"`
    Name     string        `json:"name"`
}

type PokemonEncounter struct {
    Pokemon        NamedResource           `json:"pokemon"`
    VersionDetails []PokemonVersionDetail  `json:"version_details"`
}

type PokemonVersionDetail struct {
    EncounterDetails []EncounterDetail `json:"encounter_details"`
    MaxChance        int               `json:"max_chance"`
    Version          NamedResource     `json:"version"`
}

type EncounterDetail struct {
    Chance          int           `json:"chance"`
    ConditionValues []interface{} `json:"condition_values"`
    MaxLevel        int           `json:"max_level"`
    Method          NamedResource `json:"method"`
    MinLevel        int           `json:"min_level"`
}

type NamedResource struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

type PokemonResponse struct {
    BaseExperience int    `json:"base_experience"`
    Name           string `json:"name"`
    Height         int    `json:"height"`
    Weight         int    `json:"weight"`
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

var cmds_registry = map[string]cliCommand{
    "exit": {
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    },
	"map": {
        name:        "map",
        description: "Show the map",
        callback:    commandMap,
    },
	"mapb": {
        name:        "mapb",
        description: "Show the previous map",
        callback:    commandMapb,
    },
	"explore": {
        name:        "explore",
        description: "List pokemon in a location area",
        callback:    commandExplore,
    },
	"catch": {
        name:        "catch",
        description: "Catch a pokemon in a location area",
        callback:    commandCatch,
    },
	"inspect": {
        name:        "inspect",
        description: "Inspect a caught pokemon",
        callback:    commandInspect,
    },
	"pokedex": {
        name:        "pokedex",
        description: "List all caught pokemon",
        callback:    commandPokedex,
    },
	"help": {
        name:        "help",
        description: "Show help information",
        callback:    commandHelp,
    },
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	// os.Exit(0)
	return nil
}

func commandMap(cfg *config) error {
	var res *http.Response
	var err error
	var url string
	
	if cfg.next != nil {
		url = *cfg.next
	} else {
		url = "https://pokeapi.co/api/v2/location-area"
	}

	var body []byte
	if cachedData, found := cfg.cache.Get(url); found {
		fmt.Println("Cache hit for URL:", url)
		body = cachedData
	} else {
		res, err = http.Get(url)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s", res.StatusCode, body)
		}
		
		if err != nil {
			return err
		}
		
		cfg.cache.Add(url, body)
	}

	var response LocationAreasResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return err
	}
	
	cfg.prev = response.Previous
	cfg.next = response.Next

	for _, location := range response.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	var res *http.Response
	var err error

	if cfg.prev == nil {
		return errors.New("no previous page available")
	}

	var body []byte
	if cachedData, found := cfg.cache.Get(*cfg.prev); found {
		body = cachedData
	} else {
		res, err = http.Get(*cfg.prev)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s", res.StatusCode, body)
		}
		
		if err != nil {
			return err
		}
		
		cfg.cache.Add(*cfg.prev, body)
	}

	var response LocationAreasResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return err
	}
	
	cfg.prev = response.Previous
	cfg.next = response.Next

	for _, location := range response.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandExplore(cfg *config) error {
	var res *http.Response
	var err error

	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", cfg.locationName)

	var body []byte
	if cachedData, found := cfg.cache.Get(url); found {
		body = cachedData
	} else {
		res, err = http.Get(url)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s", res.StatusCode, body)
		}
		
		if err != nil {
			return err
		}
		
		cfg.cache.Add(url, body)
	}

	var response LocationAreaDetailResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return err
	}

	for _, encounter := range response.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config) error {
	if pokemon, found := cfg.pokemon[cfg.pokemonName]; found {
		fmt.Printf("You already caught %s!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", cfg.pokemonName)

	var res *http.Response
	var err error

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", cfg.pokemonName)

	var body []byte
	if cachedData, found := cfg.cache.Get(url); found {
		body = cachedData
	} else {
		res, err = http.Get(url)
		if err != nil {
			return err
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s", res.StatusCode, body)
		}
		
		if err != nil {
			return err
		}
		
		cfg.cache.Add(url, body)
	}

	var response PokemonResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return err
	}

	// Calculate catch chance based on base experience
	// Higher base experience = harder to catch
	// Random number from 0-299, if it's greater than base experience, catch succeeds
	catchThreshold := response.BaseExperience
	randomRoll := rand.Intn(300)
	
	if randomRoll > catchThreshold {
		fmt.Printf("%s was caught!\n", response.Name)
		cfg.pokemon[response.Name] = response
	} else {
		fmt.Printf("%s escaped!\n", response.Name)
	}

	return nil
}

func commandInspect(cfg *config) error {
	pokemon, found := cfg.pokemon[cfg.pokemonName]
	if !found {
		fmt.Printf("You haven't caught %s!\n", cfg.pokemonName)
		return nil
	}
	
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Printf("Base Experience: %d\n", pokemon.BaseExperience)

	return nil
}

func commandPokedex(cfg *config) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokemon {	
		fmt.Printf("  - %s\n", pokemon.Name)
	}

	return nil
}

func main() {
	cfg := &config{
		cache: pokecache.NewCache(5 * time.Minute),
		pokemon: make(map[string]PokemonResponse),
	}
	// Create a new scanner that reads from standard input (os.Stdin)
	scanner := bufio.NewScanner(os.Stdin)

	for ; ; {
		fmt.Print("Pokedex >")

		// The Scan() method blocks until the user presses Enter
		if scanner.Scan() {
			// The input is now available in scanner.Text()
			userInput := scanner.Text()
			words := cleanInput(userInput)
			
			if len(words) == 0 {
				continue
			}
			
			command := strings.ToLower(words[0])
			pokemonName := ""
			if len(words) > 1 {
				pokemonName = words[1]
			}
			cfg.locationName = pokemonName
			cfg.pokemonName = pokemonName
			value, exists := cmds_registry[command]
			if exists {
				err := value.callback(cfg)
				if err != nil {
					fmt.Printf("Error executing command '%s': %v\n", command, err)
				}
			} else {
				// key doesn't exist
				fmt.Printf("Unknown command")
			}
		}
	}
}
