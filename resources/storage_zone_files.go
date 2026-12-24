package resources

type StorageZoneFiles struct {
	Name  string
	Files map[string]string

	client *BunnyStorageClient
}

func (sz *StorageZoneFiles) ResourceName() string { return sz.Name }

func (sz *StorageZoneFiles) Get(bunny *BunnyClient) (Resource, error) {

	zone, err := getStorageZone(bunny, sz.Name)
	if err != nil {
		return nil, err
	}

	sz.client = NewStorageClient(zone.StorageHostname.Value(), sz.Name, zone.Password.String())

	files, err := sz.client.ListFiles("/")
	if err != nil {
		return nil, err
	}

	remoteFiles := map[string]string{}

	for _, key := range files {
		content, err := sz.client.GetFile(key)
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
			if err := sz.client.PutFile(name, []byte(content)); err != nil {
				return err
			}
		}
		delete(remoteFiles, name)
	}

	for name := range remoteFiles {
		if err := sz.client.DeleteFile(name); err != nil {
			return err
		}
	}

	return nil
}

func (sz *StorageZoneFiles) PopulateGenerated(source Resource) {
}

func getStorageZone(bunny *BunnyClient, zoneName string) (*StorageZone, error) {
	remote, err := bunny.Get[[]*StorageZone]("storagezone")
	if err != nil {
		return nil, err
	}

	for _, zone := range remote {
		if zone.Name == zoneName {
			return zone, nil
		}
	}
	return nil, ErrNotFound
}
