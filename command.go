package main

import (
	"asamfab/resources"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
)

func runCommand(opts Options, action func(*resources.BunnyClient, diffResult) error) error {
	config, err := Config()
	if err != nil {
		return err
	}

	client := resources.NewBunny()
	remoteState, err := readRemoteState(client, config)
	if err != nil {
		return err
	}

	localState, err := combineState(config, remoteState)
	if err != nil {
		return err
	}

	diff, err := diffState(localState, remoteState)
	if err != nil {
		return err
	}

	for _, dr := range diff {
		if err := action(client, dr); err != nil {
			return err
		}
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

func diffState(localState *State, remoteState *State) ([]diffResult, error) {

	dir, err := os.MkdirTemp("", "asamfab-*")
	if err != nil {
		return nil, err
	}

	results := []diffResult{}

	for i, lr := range localState.Resources {
		rr := remoteState.Resources[i]

		diffResult, err := diffResource(dir, lr, rr)
		if err != nil {
			return nil, err
		}

		results = append(results, diffResult)
	}

	return results, nil
}

type diffResult struct {
	Different bool
	Local     resources.Resource
	Remote    resources.Resource
}

func diffResource(dir string, lr resources.Resource, rr resources.Resource) (diffResult, error) {
	localPath := path.Join(dir, fmt.Sprintf("%T.%s.local.json", lr, lr.ResourceName()))
	remotePath := path.Join(dir, fmt.Sprintf("%T.%s.remote.json", lr, lr.ResourceName()))

	if err := writeToDisk(localPath, lr); err != nil {
		return diffResult{}, err
	}

	if err := writeToDisk(remotePath, rr); err != nil {
		return diffResult{}, err
	}

	cmd := exec.Command("delta", remotePath, localPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	result := diffResult{
		Local:  lr,
		Remote: rr,
	}

	switch err := cmd.Run().(type) {
	case *exec.ExitError:
		if err.ExitCode() == 1 {
			result.Different = true
		}
	default:
		return result, err
	}

	return result, nil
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
