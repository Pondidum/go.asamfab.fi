package main

import (
	"asamfab/resources"
	"fmt"
	"reflect"
	"strings"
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
			fmt.Printf("%T %s\n", local, local.ResourceName())
			fmt.Println(printDiff(local, remote, ""))
		}
	}

	return nil
}

func trimValue(val any) string {
	s := fmt.Sprint(val)
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) > 50 {
		return s[:50]
	}
	return s
}

func printDiff(localState, remoteState any, prefix string) string {

	sb := &strings.Builder{}

	lf := fieldsOf(localState)
	rf := fieldsOf(remoteState)

	for i, local := range lf {
		remote := rf[i]

		lv := local.Value.Interface()
		rv := remote.Value.Interface()

		if reflect.DeepEqual(lv, rv) {
			fmt.Fprintf(sb, "  %s: %v\n", local.Key, trimValue(lv))
			continue
		}

		if local.Value.Kind() == reflect.Map {
			sb.WriteString(printDiff(lv, rv, prefix+"  "))
			continue
		}

		fmt.Fprintf(sb, "  %s: %v -> %v\n", local.Key, trimValue(rv), trimValue(lv))
	}

	return sb.String()
}

type State struct {
	Resources []resources.Resource
}

func fieldsOf(r any) []field {

	v := reflect.ValueOf(r) //.Elem()
	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		v = v.Elem()
	}

	t := reflect.TypeOf(r)
	if t.Kind() == reflect.Pointer || t.Kind() == reflect.Interface {
		t = t.Elem()
	}

	if v.Kind() == reflect.Map {
		fields := []field{}
		itr := v.MapRange()
		for itr.Next() {
			fields = append(fields, field{
				Key:   itr.Key().String(),
				Value: itr.Value(),
			})
		}
		return fields
	}

	fields := make([]field, 0, v.NumField())
	for i := range v.NumField() {
		fields = append(fields, field{
			Key:   t.Field(i).Name,
			Value: v.Field(i),
		})
	}
	return fields
}

type field struct {
	Key   string
	Value reflect.Value
}
