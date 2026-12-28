package resources

import (
	"fmt"
	"uuid"
)

type PullZone struct {
	ID               Resolved[int]
	Name             string
	Enabled          bool
	Hostnames        []Host
	StorageZoneId    Resolved[int]
	EdgeRules        []*EdgeRule
	OriginType       int
	EnableWebSockets bool
}

type Host struct {
	Value string
}

type ActionType int

const (
	ActionTypeRedirect ActionType = 1
)

type EdgeRule struct {
	Guid                Resolved[uuid.UUID]
	ActionType          ActionType
	ActionParameter1    string
	ActionParameter2    string
	ActionParameter3    string
	Triggers            []Trigger
	TriggerMatchingType MatchType
	Description         string
	Enabled             bool
	OrderIndex          int
}

type TriggerType int

const (
	TriggerTypeUrl            TriggerType = 0
	TriggerTypeUrlQueryString TriggerType = 6
)

type MatchType int

const (
	MatchTypeAny  MatchType = 0
	MatchTypeAll  MatchType = 1
	MatchTypeNone MatchType = 2
)

type Trigger struct {
	Type                TriggerType
	PatternMatches      []string
	PatternMatchingType MatchType
	Parameter1          *string
}

func (pz *PullZone) ResourceName() string { return pz.Name }

func (pz *PullZone) Get(bunny *BunnyClient) (Resource, error) {
	data, err := bunny.Get[[]*PullZone]("pullzone")
	if err != nil {
		return nil, err
	}

	return data[0], nil
}

func (pz *PullZone) Put(bunny *BunnyClient, remote Resource) error {
	if err := bunny.Post("pullzone/"+pz.ID.String(), pz); err != nil {
		return err
	}

	edgeRuleUrl := fmt.Sprintf("pullzone/%s/edgerules/addorupdate", pz.ID)
	for _, rule := range pz.EdgeRules {
		if err := bunny.Post(edgeRuleUrl, rule); err != nil {
			return err
		}
	}

	return nil
}

func (pz *PullZone) PopulateGenerated(source Resource) {
	remote := source.(*PullZone)

	pz.ID.Set(remote.ID.Value())

	if pz.StorageZoneId.Generated() {
		pz.StorageZoneId.Set(remote.StorageZoneId.Value())
	}

	for i, rule := range pz.EdgeRules {
		rule.Guid.Set(remote.EdgeRules[i].Guid.Value())
	}
}
