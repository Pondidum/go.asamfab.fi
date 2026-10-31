package resources

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type StorageZoneFiles struct {
	Name        string
	StorageZone *StorageZone `json:"-"`

	Files map[string]string
}

func (sz *StorageZoneFiles) ResourceName() string { return sz.Name }

func (sz *StorageZoneFiles) Get(apikey string) (Resource, error) {

	remoteFiles := map[string]string{}
	if err := sz.makeFileList(remoteFiles, sz.Name+"/"); err != nil {
		return nil, err
	}

	return &StorageZoneFiles{
		Name:        sz.Name,
		StorageZone: sz.StorageZone,
		Files:       remoteFiles,
	}, nil
}

func (sz *StorageZoneFiles) makeFileList(files map[string]string, path string) error {

	u, err := url.Parse("https://" + sz.StorageZone.StorageHostname.Value())
	if err != nil {
		return err
	}
	u.Path = path

	entries, err := get[[]*File](sz.StorageZone.Password.Value(), u.String())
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
	u, err := url.Parse("https://" + sz.StorageZone.StorageHostname.Value())
	if err != nil {
		return nil, err
	}
	u.Path = path

	fmt.Println("fetch", u.String())

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", sz.StorageZone.Password.Value())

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
	// Guid string
	// StorageZoneName string
	Path        string
	ObjectName  string
	IsDirectory bool
}
