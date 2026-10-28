package resources

import (
	"encoding/json"
)

type StorageZone struct {
	Id                 int `json:"-"`
	Name               string
	ZoneTier           int
	Region             string
	ReplicationRegions []string
	StorageZoneType    int
}

func (sz *StorageZone) ResourceName() string { return sz.Name }
func (sz *StorageZone) ApiPath() string      { return "storagezone" }

func (sz *StorageZone) Props() (map[string]any, error) {

	b, err := json.Marshal(sz)
	if err != nil {
		return nil, err
	}

	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}

	return m, nil
}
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
