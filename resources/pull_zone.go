package resources

type PullZone struct {
	Name             string
	Enabled          bool
	Hostnames        []Host
	StorageZoneId    Resolved[int]
	EdgeRules        []EdgeRule
	OriginType       int
	EnableWebSockets bool
}

type Host struct {
	Value string
}

type EdgeRule struct {
	ActionType          int
	ActionParameter1    string
	ActionParameter2    string
	ActionParameter3    string
	Triggers            []Trigger
	TriggerMatchingType int
	Description         string
	Enabled             bool
	OrderIndex          int
}

type Trigger struct {
	Type                int
	PatternMatches      []string
	PatternMatchingType int
	Parameter1          *string
}

func (pz *PullZone) ResourceName() string { return pz.Name }
func (pz *PullZone) ApiPath() string      { return "pullzone" }

func (pz *PullZone) Get(apikey string) (Resource, error) {
	data, err := get[[]*PullZone](apikey, "pullzone")
	if err != nil {
		return nil, err
	}

	return data[0], nil
}
