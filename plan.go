package main

import (
	"asamfab/resources"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
)

func plan(opts Options) error {

	config := Config()

	client := resources.NewBunny()
	remoteState, err := readRemoteState(client, config)
	if err != nil {
		return err
	}

	localState, err := combineState(config, remoteState)
	if err != nil {
		return err
	}

	if err := diffState(localState, remoteState); err != nil {
		return err
	}

	return nil
}

func readRemoteState(bunny *resources.BunnyClient, config []resources.Resource) (*State, error) {

	state := &State{
		Resources: make([]resources.Resource, len(config)),
	}

	for i, resource := range config {
		remote, err := resource.Get(bunny)
		if err != nil {
			return nil, err
		}
		state.Resources[i] = remote
	}

	return state, nil
}

func combineState(config []resources.Resource, remoteState *State) (*State, error) {

	for i, local := range config {
		local.PopulateGenerated(remoteState.Resources[i])
	}

	return &State{
		Resources: config,
	}, nil
}

func diffState(localState *State, remoteState *State) error {

	dir, err := os.MkdirTemp("", "asamfab-*")
	if err != nil {
		return err
	}

	localPath := path.Join(dir, "local.json")
	remotePath := path.Join(dir, "remote.json")

	if err := writeToDisk(localPath, localState); err != nil {
		return err
	}

	if err := writeToDisk(remotePath, remoteState); err != nil {
		return err
	}

	cmd := exec.Command("delta", remotePath, localPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	switch err := cmd.Run().(type) {
	case *exec.ExitError:
		if err.ExitCode() == 1 {
			fmt.Println("files differed")
		}
	default:
		return err
	}
	return nil
}

func writeToDisk(path string, content any) error {

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(content); err != nil {
		return err
	}

	return nil
}

type State struct {
	Resources []resources.Resource
}
