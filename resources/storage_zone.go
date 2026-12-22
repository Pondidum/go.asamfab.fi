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

func (sz *StorageZone) Get(bunny *BunnyClient) (Resource, error) {
	remote, err := get[[]*StorageZone](bunny.Apikey, "https://api.bunny.net/storagezone")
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

func (sz *StorageZone) Put(bunny *BunnyClient, remote Resource) error {
	return nil
}

func (sz *StorageZone) PopulateGenerated(source Resource) {
	remote := source.(*StorageZone)
	if sz.ID.Generated() {
		sz.ID.Set(remote.ID.Value())
	}
	if sz.StorageHostname.Generated() {
		sz.StorageHostname.Set(remote.StorageHostname.Value())
	}
	if sz.Password.Generated() {
		sz.Password.Set(remote.Password.Value())
	}
}
