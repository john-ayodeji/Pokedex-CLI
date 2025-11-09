# Pokedex CLI

A small interactive command-line Pokedex that uses the public PokéAPI to explore location areas and attempt to catch Pokémon. The CLI is implemented in Go and ships with a tiny in-memory cache in `internal/pokecache.go`.

## Repository layout

- `main.go` — REPL and command implementations (explore, catch, inspect, map, mapb, pokedex, help, exit).
- `internal/pokecache.go` — simple cache used to reduce API calls.
- `cleaninput.go`, `cleaninput_test.go` — helper code and tests.
- `go.mod` — Go module file.

## Prerequisites

- Go (1.16+) installed. In WSL, make sure `go` is available in your shell path.
- Network access to `https://pokeapi.co` (the app makes live API calls).

## Build

From the project root (WSL bash):

```bash
go build -o pokedex ./main.go
```

This produces a `pokedex` binary in the current directory.

## Run (local)

Interactive (local) run:

```bash
./pokedex
# or
go run ./main.go
```

You will see the prompt `Pokedex >`. Type `help` for a list of available commands.

## Commands / Usage

- `help` — show the help message
- `map` — list (page) location areas
- `mapb` — previous page of location areas
- `explore <location-area>` — list Pokémon encountered in a location area
- `catch <pokemon-name>` — attempt to catch a Pokémon (uses base_experience to determine chance)
- `inspect <pokemon-name>` — show details for a caught Pokémon
- `pokedex` — list all caught Pokémon
- `exit` — quit

Notes:
- Commands that take names are case-insensitive.
- The project stores caught Pokémon in an in-memory map — restarting the program clears your catches.

