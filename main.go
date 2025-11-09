package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	pokecache "github.com/john-ayodeji/pokedexCLI/internal"
)

var offset int = 0
var limit int = 20

type commands struct {
	name        string
	description string
	callback    func() error
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
	} `json:"pokemon"`
}

type Pokemon struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          map[string]int
	Types          []string
}

type LocationAreaData struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationData struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
map: Explore cities in pokeworld
mapb: View previous set of locations
explore <location-area>: Explore a specific location area and list all Pokémon
catch <pokemon-name>: Attempt to catch a Pokémon by name (e.g. 'catch pikachu')
inspect <pokemon-name>: Inspect a caught Pokémon and view its details
pokedex: List all the Pokémon you've caught`)
	return nil
}

var cache = pokecache.NewCache(5 * time.Minute)

// user's caught pokedex
var pokedex = make(map[string]Pokemon)

func fetchData() error {
	var jsonData LocationData
	var names []string

	url := "https://pokeapi.co/api/v2/location-area/?limit=20&offset=" + strconv.Itoa(offset)

	// check if data is cached
	if data, ok := cache.Get(url); ok {
		fmt.Println("Using cached data!")
		if err := json.Unmarshal(data, &jsonData); err != nil {
			return errors.New("failed to decode cached data")
		}
	} else {
		res, err := http.Get(url)
		if err != nil {
			return errors.New("Error fetching data, try again")
		}
		if res.StatusCode > 299 {
			return errors.New("Network error, try again")
		}
		defer res.Body.Close()

		decoder := json.NewDecoder(res.Body)
		if err := decoder.Decode(&jsonData); err != nil {
			return errors.New("Something went wrong decoding response")
		}

		// store response in cache
		rawData, _ := json.Marshal(jsonData)
		cache.Add(url, rawData)
	}

	for _, r := range jsonData.Results {
		names = append(names, r.Name)
	}
	for _, n := range names {
		fmt.Println(n)
	}

	return nil
}

func commandMap() error {
	fetchData()

	offsets := &offset
	*offsets += limit

	return nil
}

func commandMapB() error {
	offsets := &offset
	*offsets -= limit

	fetchData()

	return nil
}

func commandExplore(args []string) error {
	if len(args) == 0 {
		fmt.Println("Please provide a location area to explore.")
		return nil
	}

	locationArea := args[0]
	fmt.Printf("Exploring %s...\n", locationArea)

	url := "https://pokeapi.co/api/v2/location-area/" + locationArea

	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error fetching data: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return fmt.Errorf("Network error: %s", res.Status)
	}

	var data struct {
		PokemonEncounters []struct {
			Pokemon struct {
				Name string `json:"name"`
			} `json:"pokemon"`
		} `json:"pokemon_encounters"`
	}

	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return fmt.Errorf("Error decoding JSON: %v", err)
	}

	fmt.Println("Found Pokemon:")
	for _, p := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}

	return nil
}
func commandCatch(args []string) error {
	if len(args) == 0 {
		fmt.Println("Please provide a Pokemon name to catch.")
		return nil
	}

	name := strings.ToLower(args[0])
	displayName := name

	fmt.Printf("Throwing a Pokeball at %s...\n", displayName)

	// if already caught
	if _, ok := pokedex[name]; ok {
		fmt.Printf("%s was already caught!\n", displayName)
		return nil
	}

	// fetch pokemon data
	safeName := url.PathEscape(name)
	urlStr := "https://pokeapi.co/api/v2/pokemon/" + safeName
	res, err := http.Get(urlStr)
	if err != nil {
		return fmt.Errorf("Error fetching data: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		fmt.Printf("Pokemon %s not found.\n", displayName)
		return nil
	}
	if res.StatusCode > 299 {
		return fmt.Errorf("Network error: %s", res.Status)
	}

	var p struct {
		Name           string `json:"name"`
		BaseExperience int    `json:"base_experience"`
		Height         int    `json:"height"`
		Weight         int    `json:"weight"`
		Stats          []struct {
			BaseStat int `json:"base_stat"`
			Stat     struct {
				Name string `json:"name"`
			} `json:"stat"`
		} `json:"stats"`
		Types []struct {
			Type struct {
				Name string `json:"name"`
			} `json:"type"`
		} `json:"types"`
	}
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		return fmt.Errorf("Error decoding JSON: %v", err)
	}

	// determine catch chance (higher base exp -> harder)
	// chance = 90 / (baseExp + 100)
	base := p.BaseExperience
	chance := 0.0
	if base >= 0 {
		chance = 90.0 / float64(base+100)
	} else {
		chance = 0.5
	}

	// seed rand (do once is fine; reseed to keep behavior varied)
	rand.Seed(time.Now().UnixNano())
	r := rand.Float64()
	if r < chance {
		// build stats map and types slice
		statsMap := make(map[string]int)
		for _, s := range p.Stats {
			statsMap[s.Stat.Name] = s.BaseStat
		}
		var typesSlice []string
		for _, t := range p.Types {
			typesSlice = append(typesSlice, t.Type.Name)
		}

		// caught
		pokedex[name] = Pokemon{
			Name:           p.Name,
			BaseExperience: p.BaseExperience,
			Height:         p.Height,
			Weight:         p.Weight,
			Stats:          statsMap,
			Types:          typesSlice,
		}
		fmt.Printf("%s was caught!\n", displayName)
	} else {
		fmt.Printf("%s escaped!\n", displayName)
	}

	return nil
}

func commandInspect(args []string) error {
	if len(args) == 0 {
		fmt.Println("Please provide a Pokemon name to inspect.")
		return nil
	}

	name := strings.ToLower(args[0])
	p, ok := pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	// print details
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)
	fmt.Println("Stats:")
	// print in common order if available
	order := []string{"hp", "attack", "defense", "special-attack", "special-defense", "speed"}
	for _, k := range order {
		if v, ok := p.Stats[k]; ok {
			fmt.Printf("  -%s: %d\n", k, v)
		}
	}
	// print any other stats present
	for k, v := range p.Stats {
		found := false
		for _, okk := range order {
			if okk == k {
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("  -%s: %d\n", k, v)
		}
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t)
	}

	return nil
}

func commandPokedex() error {
	if len(pokedex) == 0 {
		fmt.Println("Your Pokedex is empty.")
		return nil
	}

	fmt.Println("Your Pokedex:")
	names := make([]string, 0, len(pokedex))
	for k := range pokedex {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf(" - %s\n", n)
	}

	return nil
}

func main() {
	cliCommands := map[string]commands{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Explore cities in pokeworld",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Go to preious sets of locations",
			callback:    commandMapB,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			callback:    commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}
		cmdName := strings.ToLower(parts[0])
		if cmdName == "better" || cmdName == "kinda" || cmdName == "is" {
			continue
		}
		// special-case explore which takes an argument
		if cmdName == "explore" {
			if err := commandExplore(parts[1:]); err != nil {
				fmt.Fprintln(os.Stderr, "command error:", err)
			}
			continue
		}
		// special-case catch which takes a pokemon name
		if cmdName == "catch" {
			if err := commandCatch(parts[1:]); err != nil {
				fmt.Fprintln(os.Stderr, "command error:", err)
			}
			continue
		}
		// special-case inspect which takes a pokemon name
		if cmdName == "inspect" {
			if err := commandInspect(parts[1:]); err != nil {
				fmt.Fprintln(os.Stderr, "command error:", err)
			}
			continue
		}
		if cmd, ok := cliCommands[cmdName]; ok {
			if err := cmd.callback(); err != nil {
				fmt.Fprintln(os.Stderr, "command error:", err)
			}
		} else {
			fmt.Println("Invalid Command")
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "input error: %v\n", err)
	}
}
