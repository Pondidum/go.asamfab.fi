package resources

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type StorageZoneFiles struct {
	Name  string
	Files map[string]string
}

func (sz *StorageZoneFiles) ResourceName() string { return sz.Name }

func (sz *StorageZoneFiles) Get(bunny *BunnyClient) (Resource, error) {

	zone, err := sz.getStorageZone(bunny)
	if err != nil {
		return nil, err
	}

	remoteFiles := map[string]string{}
	if err := sz.makeFileList(zone, remoteFiles, sz.Name+"/"); err != nil {
		return nil, err
	}

	return &StorageZoneFiles{
		Name:  sz.Name,
		Files: remoteFiles,
	}, nil
}

func (sz *StorageZoneFiles) getStorageZone(bunny *BunnyClient) (*StorageZone, error) {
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

func (sz *StorageZoneFiles) PopulateGenerated(source Resource) {
}

func (sz *StorageZoneFiles) makeFileList(zone *StorageZone, files map[string]string, path string) error {

	u, err := url.Parse("https://" + zone.StorageHostname.Value())
	if err != nil {
		return err
	}
	u.Path = path

	entries, err := get[[]*File](zone.Password.Value(), u.String())
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entrypath := entry.Path + entry.ObjectName

		if entry.IsDirectory {
			if err := sz.makeFileList(zone, files, entrypath+"/"); err != nil {
				return err
			}
		} else {
			content, err := sz.fetchContent(zone, entrypath)
			if err != nil {
				return err
			}

			key := strings.TrimPrefix(entrypath, "/"+sz.Name+"/")

			files[key] = string(content)
		}
	}

	return nil
}

func (sz *StorageZoneFiles) fetchContent(zone *StorageZone, path string) ([]byte, error) {
	u, err := url.Parse("https://" + zone.StorageHostname.Value())
	if err != nil {
		return nil, err
	}
	u.Path = path

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", zone.Password.Value())

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(string(content))
	}
	return content, nil
}

type File struct {
	Path        string
	ObjectName  string
	IsDirectory bool
}
