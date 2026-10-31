package main

import (
	"reflect"
	"testing"
)

func TestTopLevelDiff(t *testing.T) {

	left := &TestContainer{
		Number: 23,
		String: "yes",
		Map: map[string]string{
			"one": "1",
			"two": "2",
		},
		Struct: Child{
			Number: 17,
			String: "child",
		},
	}
	right := &TestContainer{
		Number: 23,
		String: "no",
		Map: map[string]string{
			"one": "1",
			"two": "2",
		},
		Struct: Child{
			Number: 17,
			String: "child",
		},
	}

	diff := newdiff(left, right)

	expected := []entry{
		{Name: "Number", Left: 23, Right: 23},
		{Name: "String", Left: "yes", Right: "no", Changed: true},
		{Name: "Map", Left: left.Map, Right: right.Map},
		{Name: "Struct", Left: left.Struct, Right: right.Struct},
	}
	requireEqual(t, expected, diff)
}

func TestMapDiff(t *testing.T) {

	left := &TestContainer{
		Number: 23,
		String: "yes",
		Map: map[string]string{
			"one": "1",
			"two": "2",
		},
		Struct: Child{
			Number: 17,
			String: "child",
		},
	}
	right := &TestContainer{
		Number: 23,
		String: "yes",
		Map: map[string]string{
			"one": "1",
			"two": "5",
		},
		Struct: Child{
			Number: 17,
			String: "child",
		},
	}

	diff := newdiff(left, right)

	expected := []entry{
		{Name: "Number", Left: 23, Right: 23},
		{Name: "String", Left: "yes", Right: "yes"},
		{Name: "Map", Left: left.Map, Right: right.Map, Changed: true, Details: []entry{
			{Name: "one", Left: "1", Right: "1"},
			{Name: "two", Left: "2", Right: "5", Changed: true},
		}},
		{Name: "Struct", Left: left.Struct, Right: right.Struct},
	}
	requireEqual(t, expected, diff)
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
				Value: itr.Value().Interface(),
				Type:  itr.Value().Type(),
			})
		}
		return fields
	}

	fields := make([]field, 0, v.NumField())
	for i := range v.NumField() {
		fields = append(fields, field{
			Key:   t.Field(i).Name,
			Type:  t.Field(i).Type,
			Value: v.Field(i).Interface(),
		})
	}
	return fields
}

type field struct {
	Key   string
	Value any
	Type  reflect.Type
}

func newdiff(left, right any) []entry {

	lFields := fieldsOf(left)
	rFields := fieldsOf(right)

	entries := []entry{}
	for i, lf := range lFields {
		rf := rFields[i]

		change := entry{Name: lf.Key, Left: lf.Value, Right: rf.Value}

		if !reflect.DeepEqual(lf.Value, rf.Value) {
			change.Changed = true

			switch lf.Type.Kind() {
			case reflect.Map:
				change.Details = newdiff(lf.Value, rf.Value)
			}
		}

		entries = append(entries, change)
	}

	return entries
}

type entry struct {
	Name    string
	Changed bool
	Left    any
	Right   any

	Details []entry
}

func requireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Errorf("expected no error, but was %v", err)
	}
}

func requireEqual(t *testing.T, expected any, actual any) {
	t.Helper()

	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected: \n\t%v\nbut got\n\t%v", expected, actual)
	}
}

type TestContainer struct {
	Number int
	String string
	Map    map[string]string
	Struct Child
}

type Child struct {
	Number int
	String string
}
