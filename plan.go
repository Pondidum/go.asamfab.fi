package main

import (
	"asamfab/resources"
	"fmt"
)

var components = []resources.Resource{
	&resources.StorageZone{
		Name:               "go-asamfab-fi",
		Region:             "SE",
		ReplicationRegions: []string{"LA"},
	},
	&resources.PullZone{
		Name:    "go-asamfab-fi",
		Enabled: true,
		Hostnames: []resources.Host{
			{Value: "go-asamfab-fi.b-cdn.net"},
			{Value: "go.asamfab.fi"},
		},
		StorageZoneId: 2007187,
		EdgeRules: []resources.EdgeRule{
			{
				ActionType:       1,
				ActionParameter1: "https://github.com/pondidum/%{Path.0}",
				ActionParameter2: "301",
				Triggers: []resources.Trigger{
					{
						Type:                0,
						PatternMatches:      []string{"https://go.asamfab.fi/*"},
						PatternMatchingType: 0,
						Parameter1:          new(string),
					},
					{
						Type:                6,
						PatternMatches:      []string{"?go-get=1"},
						PatternMatchingType: 2,
						Parameter1:          nil,
					},
				},
				TriggerMatchingType: 1,
				Description:         "not-go-get",
				Enabled:             true,
				OrderIndex:          0,
			},
		},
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
