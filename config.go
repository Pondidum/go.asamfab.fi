package main

import "asamfab/resources"

func Config() []resources.Resource {

	storage := &resources.StorageZone{
		ID:                 resources.Generated[int](),
		Name:               "go-asamfab-fi",
		Region:             "SE",
		ReplicationRegions: []string{"LA"},
	}

	pullzone := &resources.PullZone{
		Name:    "go-asamfab-fi",
		Enabled: true,
		Hostnames: []resources.Host{
			{Value: "go-asamfab-fi.b-cdn.net"},
			{Value: "go.asamfab.fi"},
		},
		OriginType:    2,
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
	}

	return []resources.Resource{
		storage,
		pullzone,
	}
}
