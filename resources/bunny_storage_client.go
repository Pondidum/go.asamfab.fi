package resources

import (
	"bytes"
	"encoding/json"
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
	req, err := sc.createRequest("GET", key, nil)
	if err != nil {
		return nil, err
	}

	body, err := doRequest(req)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	return io.ReadAll(body)
}

func (sc *BunnyStorageClient) PutFile(key string, content []byte) error {
	req, err := sc.createRequest("PUT", key, bytes.NewReader(content))
	if err != nil {
		return nil
	}
	req.Header.Add("Content-Type", "application/octet-stream")

	body, err := doRequest(req)
	if err != nil {
		return err
	}
	defer body.Close()

	return nil
}

func (sc *BunnyStorageClient) DeleteFile(key string) error {

	req, err := sc.createRequest("DELETE", key, nil)
	if err != nil {
		return nil
	}
	body, err := doRequest(req)
	if err != nil {
		return err
	}
	defer body.Close()

	return nil
}

func (sc *BunnyStorageClient) ListFiles(path string) ([]string, error) {
	req, err := sc.createRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	body, err := doRequest(req)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	var entries []File
	if err := json.NewDecoder(body).Decode(&entries); err != nil {
		return nil, err
	}

	files := []string{}
	for _, entry := range entries {
		entrypath := strings.TrimPrefix(entry.Path+entry.ObjectName, "/"+sc.base+"/")

		if entry.IsDirectory {
			f, err := sc.ListFiles(entrypath + "/")
			if err != nil {
				return nil, err
			}
			files = append(files, f...)
		} else {
			files = append(files, entrypath)
		}
	}

	return files, nil
}

func (sc *BunnyStorageClient) createRequest(method string, path string, body io.Reader) (*http.Request, error) {
	u, err := url.Parse(sc.Url)
	if err != nil {
		return nil, err
	}
	if u.Path, err = url.JoinPath(sc.base, path); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", sc.Password)
	return req, nil
}
