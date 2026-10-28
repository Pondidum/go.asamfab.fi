package main

import (
	"asamfab/resources"
	"fmt"
	"maps"
	"reflect"
	"strings"
)

var components = []resources.Resource{
	&resources.StorageZone{
		Name:               "go-asamfab-fi",
		Region:             "SE",
		ReplicationRegions: []string{"LA"},
	},
}

func plan(options Options) error {

	for _, resource := range components {
		remote, err := resource.Get(options.ApiKey)
		if err == resources.ErrNotFound {
			fmt.Printf("%T %s: create\n", resource, resource.ResourceName())
			continue
		}
		if err != nil {
			return err
		}

		diff, err := Diff(resource, remote)
		if err != nil {
			return err
		}

		if diff.Changed() {
			fmt.Printf("%T: %s\n", resource, resource.ResourceName())
			fmt.Println(diff.String())
			continue
		}

		fmt.Printf("%T %s: no changes\n", resource, resource.ResourceName())
	}

	return nil
}

func Diff(local resources.Resource, remote resources.Resource) (*diff, error) {
	lp, err := local.Props()
	if err != nil {
		return nil, err
	}

	rp, err := remote.Props()
	if err != nil {
		return nil, err
	}

	d := &diff{
		Changes:   map[string]change{},
		Additions: map[string]any{},
		Unchanged: map[string]any{},
		Removals:  map[string]any{},
	}

	for lk, lv := range lp {

		if rv, found := rp[lk]; found {
			if reflect.DeepEqual(rv, lv) {
				d.Unchanged[lk] = lv
			} else {
				d.Changes[lk] = change{Old: rv, New: lv}
			}
		} else {
			d.Additions[lk] = lv
		}
		delete(rp, lk)
	}

	maps.Copy(d.Removals, rp)

	return d, nil
}

type diff struct {
	Unchanged map[string]any
	Changes   map[string]change
	Additions map[string]any
	Removals  map[string]any
}

func (d *diff) Changed() bool {
	return len(d.Changes) > 0 ||
		len(d.Additions) > 0 ||
		len(d.Removals) > 0
}

func (d *diff) String() string {
	sb := &strings.Builder{}
	for k, v := range d.Unchanged {
		fmt.Fprintf(sb, "    %s: %v\n", k, v)
	}
	for k, v := range d.Changes {
		fmt.Fprintf(sb, "  ~ %s: %v -> %v\n", k, v.Old, v.New)
	}
	for k, v := range d.Additions {
		fmt.Fprintf(sb, "  + %s: %v\n", k, v)
	}
	for k, v := range d.Removals {
		fmt.Fprintf(sb, "  - %s: %v\n", k, v)
	}
	return sb.String()
}

type change struct {
	Old any
	New any
}
