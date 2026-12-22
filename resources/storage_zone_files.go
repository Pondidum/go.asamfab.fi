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

	zone *StorageZone
}

func (sz *StorageZoneFiles) ResourceName() string { return sz.Name }

func (sz *StorageZoneFiles) Get(bunny *BunnyClient) (Resource, error) {

	var err error
	if sz.zone, err = sz.getStorageZone(bunny); err != nil {
		return nil, err
	}

	remoteFiles := map[string]string{}
	if err := sz.makeFileList(remoteFiles, sz.Name+"/"); err != nil {
		return nil, err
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

func (sz *StorageZoneFiles) makeFileList(files map[string]string, path string) error {

	u, err := url.Parse("https://" + sz.zone.StorageHostname.Value())
	if err != nil {
		return err
	}
	u.Path = path

	entries, err := get[[]*File](sz.zone.Password.Value(), u.String())
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entrypath := entry.Path + entry.ObjectName

		if entry.IsDirectory {
			if err := sz.makeFileList(files, entrypath+"/"); err != nil {
				return err
			}
		} else {
			content, err := sz.fetchContent(entrypath)
			if err != nil {
				return err
			}

			key := strings.TrimPrefix(entrypath, "/"+sz.Name+"/")

			files[key] = string(content)
		}
	}

	return nil
}

func (sz *StorageZoneFiles) fetchContent(path string) ([]byte, error) {
	u, err := url.Parse("https://" + sz.zone.StorageHostname.Value())
	if err != nil {
		return nil, err
	}
	u.Path = path

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", sz.zone.Password.Value())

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
