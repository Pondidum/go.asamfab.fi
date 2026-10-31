package resources

type StorageZone struct {
	ID                 Resolved[int]
	Name               string
	ZoneTier           int
	Region             string
	ReplicationRegions []string
	StorageZoneType    int

	StorageHostname Resolved[string]
	Password        Resolved[string]
}

func (sz *StorageZone) ResourceName() string { return sz.Name }

func (sz *StorageZone) Get(apikey string) (Resource, error) {
	remote, err := get[[]*StorageZone](apikey, "https://api.bunny.net/storagezone")
	if err != nil {
		return nil, err
	}

	for _, zone := range remote {
		if zone.Name == sz.Name {
			return zone, nil
		}
	}

	return nil, ErrNotFound
}
