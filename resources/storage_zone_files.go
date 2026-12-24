package resources

import (
	"net/url"
)

type StorageZoneFiles struct {
	Name  string
	Files map[string]string

	zone *StorageZone
}

func (sz *StorageZoneFiles) ResourceName() string { return sz.Name }

func (sz *StorageZoneFiles) Get(bunny *BunnyClient) (Resource, error) {

	var err error
	if sz.zone, err = sz.getStorageZone(bunny); err != nil {
		return nil, err
	}

	storage := NewStorageClient(sz.zone.StorageHostname.Value(), sz.Name, sz.zone.Password.String())

	files, err := storage.ListFiles("/")
	if err != nil {
		return nil, err
	}

	remoteFiles := map[string]string{}

	for _, key := range files {
		content, err := storage.GetFile(key)
		if err != nil {
			return nil, err
		}
		remoteFiles[key] = string(content)
	}

	return &StorageZoneFiles{
		Name:  sz.Name,
		Files: remoteFiles,
	}, nil
}

func (sz *StorageZoneFiles) Put(bunny *BunnyClient, remote Resource) error {
	remoteFiles := remote.(*StorageZoneFiles).Files

	for name, content := range sz.Files {
		remoteContent, found := remoteFiles[name]
		if !found || content != remoteContent {
			u, err := url.Parse("https://" + sz.zone.StorageHostname.Value())
			if err != nil {
				return err
			}
			u.Path = sz.Name + "/" + name

			if err := put(sz.zone.Password.Value(), u.String(), []byte(content)); err != nil {
				return err
			}
		}
		delete(remoteFiles, name)
	}

	for name := range remoteFiles {
		u, err := url.Parse("https://" + sz.zone.StorageHostname.Value())
		if err != nil {
			return err
		}
		u.Path = sz.Name + "/" + name

		if err := del(sz.zone.Password.Value(), u.String()); err != nil {
			return err
		}
	}

	return nil
}

func (sz *StorageZoneFiles) getStorageZone(bunny *BunnyClient) (*StorageZone, error) {
	remote, err := bunny.Get[[]*StorageZone]("storagezone")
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

func (sz *StorageZoneFiles) PopulateGenerated(source Resource) {
}
