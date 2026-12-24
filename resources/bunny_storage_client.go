package resources

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func NewStorageClient(storageHostName string, bucketName string, password string) *BunnyStorageClient {
	return &BunnyStorageClient{
		Url:      "https://" + storageHostName,
		base:     bucketName,
		Password: password,
	}
}

type BunnyStorageClient struct {
	Url      string
	base     string
	Password string
}

type File struct {
	Path        string
	ObjectName  string
	IsDirectory bool
}

func (sc *BunnyStorageClient) GetFile(key string) ([]byte, error) {
	return sc.makeRequestRaw(sc.base + "/" + key)
}

func (sc *BunnyStorageClient) ListFiles(path string) ([]string, error) {
	files := []string{}

	entries, err := sc.makeRequest[[]*File](path)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		entrypath := entry.Path + entry.ObjectName

		if entry.IsDirectory {
			f, err := sc.ListFiles(entrypath + "/")
			if err != nil {
				return nil, err
			}
			files = append(files, f...)
		} else {
			key := strings.TrimPrefix(entrypath, "/"+sc.base+"/")
			files = append(files, key)
		}
	}

	return files, nil
}

func (sc *BunnyStorageClient) makeRequest[T any](path string) (T, error) {
	target := new(T)

	content, err := sc.makeRequestRaw(path)
	if err != nil {
		return *target, err
	}

	if err := json.Unmarshal(content, &target); err != nil {
		return *target, err
	}

	return *target, nil
}

func (sc *BunnyStorageClient) makeRequestRaw(path string) ([]byte, error) {
	u, err := url.Parse(sc.Url)
	if err != nil {
		return nil, err
	}
	if path == "/" {
		u.Path = sc.base + "/"
	} else {
		u.Path = path
	}

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", sc.Password)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		body = []byte("error reading body")
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	return body, nil
}
