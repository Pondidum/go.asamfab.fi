package resources

type StorageZone struct {
	Name               string
	ZoneTier           int
	Region             string
	ReplicationRegions []string
	StorageZoneType    int
}

func (sz *StorageZone) ResourceName() string { return sz.Name }
func (sz *StorageZone) ApiPath() string      { return "storagezone" }

func (sz *StorageZone) Get(apikey string) (Resource, error) {

	data, err := get(apikey, "storagezone")
	if err != nil {
		return nil, err
	}

	remote := []*StorageZone{}
	if err := json.Unmarshal(data, &remote); err != nil {
		return nil, err
	}

	for _, zone := range remote {
		if zone.Name == sz.Name {
			return zone, nil
		}
	}

	return nil, ErrNotFound
}
