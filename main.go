package main

import (
	"asamfab/resources"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s", err)
		os.Exit(1)
	}
}

func run(args []string) error {

	commands := map[string]func(*resources.BunnyClient, diffResult) error{
		"apply": applyAction,
		"plan":  planAction,
	}

	if len(args) < 1 {
		return fmt.Errorf("expected a command (%s)\n", strings.Join(slices.Collect(maps.Keys(commands)), ", "))
	}

	cmd, found := commands[strings.ToLower(args[0])]
	if !found {
		return fmt.Errorf("invalid command. valid commands: %s\n", strings.Join(slices.Collect(maps.Keys(commands)), ", "))
	}

	opts := Options{
		ApiKey: os.Getenv("BUNNY_APIKEY"),
	}

	f := flag.NewFlagSet("", flag.ContinueOnError)
	f.BoolVar(&opts.Verbose, "verbose", false, "")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}

	opts.Args = f.Args()

	if err := runCommand(opts, cmd); err != nil {
		return err
	}

	return nil

}

type Options struct {
	Args    []string
	ApiKey  string
	Verbose bool
}
