package main

import (
	"asamfab/resources"
	"fmt"
	"reflect"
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

	diffState(localState, remoteState)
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

func diffState(localState *State, remoteState *State) any {

	for i, local := range localState.Resources {
		remote := remoteState.Resources[i]

		if reflect.DeepEqual(local, remote) {
			fmt.Printf("%T %s: no changes\n", local, local.ResourceName())
		} else {
			fmt.Printf("%T %s: changes!\n", local, local.ResourceName())
			fmt.Println(local)
			fmt.Println(remote)
		}
	}

	return nil
}

type State struct {
	Resources []resources.Resource
}
