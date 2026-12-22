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

func (pz *PullZone) Get(bunny *BunnyClient) (Resource, error) {
	data, err := get[[]*PullZone](bunny.Apikey, "https://api.bunny.net/pullzone")
	if err != nil {
		return nil, err
	}

	return data[0], nil
}

func (pz *PullZone) Put(bunny *BunnyClient, remote Resource) error {
	return nil
}

func (pz *PullZone) PopulateGenerated(source Resource) {
	remote := source.(*PullZone)

	if pz.StorageZoneId.Generated() {
		pz.StorageZoneId.Set(remote.StorageZoneId.Value())
	}
}
