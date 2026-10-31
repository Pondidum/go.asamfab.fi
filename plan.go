package main

import (
	"asamfab/resources"
	"fmt"
)

func plan(options Options) error {

	for _, resource := range Config() {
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

		diff.Apply(resource)

		if diff.Changed() || options.Verbose {
			fmt.Printf("%T: %s\n", resource, resource.ResourceName())
			fmt.Println(diff.String())
			continue
		}

		fmt.Printf("%T %s: no changes\n", resource, resource.ResourceName())
	}

	return nil
}
