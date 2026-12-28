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

func Config() ([]resources.Resource, error) {

	bucket, err := GenerateContent(
		GithubLink("pondidum", "lab"),
		GithubLink("pondidum", "goes"),
		GithubLink("pondidum", "htmc"),
	)
	if err != nil {
		return nil, err
	}

	storage := &resources.StorageZone{
		ID:                 resources.Generated[int](),
		Name:               "go-asamfab-fi",
		Region:             "SE",
		ReplicationRegions: []string{"LA"},
		Password:           resources.Generated[string](),
		StorageHostname:    resources.Generated[string](),
	}

	files := &resources.StorageZoneFiles{
		Name:  storage.Name,
		Files: bucket,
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
		EdgeRules: []*resources.EdgeRule{
			{
				ActionType:       resources.ActionTypeRedirect,
				ActionParameter1: "https://github.com/pondidum/%{Path.0}",
				ActionParameter2: "301",
				Triggers: []resources.Trigger{
					{
						Type:                resources.TriggerTypeUrl,
						PatternMatches:      []string{"https://go.asamfab.fi/*"},
						PatternMatchingType: resources.MatchTypeAny,
						Parameter1:          new(string),
					},
					{
						Type:                resources.TriggerTypeUrlQueryString,
						PatternMatches:      []string{"?go-get=1"},
						PatternMatchingType: resources.MatchTypeNone,
						Parameter1:          nil,
					},
					{
						Type:                resources.TriggerTypeUrl,
						PatternMatches:      []string{"https://go.asamfab.fi/"},
						PatternMatchingType: resources.MatchTypeNone,
						Parameter1:          new(string),
					},
				},
				TriggerMatchingType: resources.MatchTypeAll,
				Description:         "not-go-get",
				Enabled:             true,
				OrderIndex:          1,
			},
		},
	}

	return []resources.Resource{
		storage,
		pullzone,
		files,
	}, nil
}
