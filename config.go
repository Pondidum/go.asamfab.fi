package main

import (
	"asamfab/resources"
	"os"
)

func readFile(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(content)
}

func Config() []resources.Resource {

	storage := &resources.StorageZone{
		ID:                 resources.Generated[int](),
		Name:               "go-asamfab-fi",
		Region:             "SE",
		ReplicationRegions: []string{"LA"},
		Password:           resources.Generated[string](),
		StorageHostname:    resources.Generated[string](),
	}

	files := &resources.StorageZoneFiles{
		Name:        storage.Name,
		StorageZone: storage,
		Files: map[string]string{
			"index.html":      readFile("content/index.html"),
			"lab/index.html":  readFile("content/lab/index.html"),
			"goes/index.html": readFile("content/goes/index.html"),
		},
	}

	pullzone := &resources.PullZone{
		Name:    "go-asamfab-fi",
		Enabled: true,
		Hostnames: []resources.Host{
			{Value: "go-asamfab-fi.b-cdn.net"},
			{Value: "go.asamfab.fi"},
		},
		OriginType:       2,
		StorageZoneId:    storage.ID,
		EnableWebSockets: true,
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
		files,
	}
}
