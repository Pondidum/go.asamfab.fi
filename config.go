package main

import "asamfab/resources"

var storage = &resources.StorageZone{
	ID:                 resources.Generated(),
	Name:               "go-asamfab-fi",
	Region:             "SE",
	ReplicationRegions: []string{"LA"},
}

var components = []resources.Resource{
	storage,
	&resources.PullZone{
		Name:    "go-asamfab-fi",
		Enabled: true,
		Hostnames: []resources.Host{
			{Value: "go-asamfab-fi.b-cdn.net"},
			{Value: "go.asamfab.fi"},
		},
		StorageZoneId: storage.ID,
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
