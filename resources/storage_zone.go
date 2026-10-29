package resources

type StorageZone struct {
	ID                 Resolved[int]
	Name               string
	ZoneTier           int
	Region             string
	ReplicationRegions []string
	StorageZoneType    int
}

func (sz *StorageZone) ResourceName() string { return sz.Name }
func (sz *StorageZone) ApiPath() string      { return "storagezone" }

func (sz *StorageZone) Get(apikey string) (Resource, error) {

	remote, err := get[[]*StorageZone](apikey, "storagezone")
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
