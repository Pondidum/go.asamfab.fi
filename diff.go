package main

import (
	"asamfab/resources"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"
)

func toMap(r resources.Resource) (map[string]any, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}

	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}

	return m, nil
}

func Diff(local resources.Resource, remote resources.Resource) (*diff, error) {
	lp, err := toMap(local)
	if err != nil {
		return nil, err
	}

	rp, err := toMap(remote)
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
