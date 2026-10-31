package main

import (
	"asamfab/resources"
	"fmt"
	"maps"
	"reflect"
	"strings"
)

func toMap(r any) (map[string]any, error) {

	m := map[string]any{}
	v := reflect.ValueOf(r).Elem()
	t := reflect.TypeOf(r).Elem()
	for i := range v.NumField() {
		val := v.Field(i).Interface()
		key := t.Field(i).Name

		m[key] = val
	}

	return m, nil
}

func Diff(local any, remote any) (*diff, error) {
	lp, err := toMap(local)
	if err != nil {
		return nil, err
	}

	rp, err := toMap(remote)
	if err != nil {
		return nil, err
	}

	d := &diff{
		Generated: map[string]any{},
		Changes:   map[string]change{},
		Additions: map[string]any{},
		Unchanged: map[string]any{},
		Removals:  map[string]any{},
	}

	for lk, lv := range lp {

		if rv, found := rp[lk]; found {
			if ri, ok := lv.(generatable); ok && ri.Generated() {
				d.Generated[lk] = rv
			} else if reflect.DeepEqual(rv, lv) {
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

type generatable interface {
	Generated() bool
}

type diff struct {
	Generated map[string]any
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

func (d *diff) Apply(resource resources.Resource) {

	r := reflect.ValueOf(resource).Elem()

	for k, v := range d.Generated {
		field := r.FieldByName(k)
		field.Set(reflect.ValueOf(v))
	}
}

func (d *diff) String() string {
	sb := &strings.Builder{}
	for k, v := range d.Generated {
		fmt.Fprintf(sb, "    %s: %v\n", k, v)
	}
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
