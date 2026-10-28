package resources

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var ErrNotFound = errors.New("Not Found")

func get[T any](apikey string, path string) (T, error) {
	url := fmt.Sprintf("https://api.bunny.net/%s", path)
	remote := new(T)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return *remote, err
	}

	req.Header.Add("AccessKey", apikey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return *remote, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, err := io.ReadAll(res.Body)
		if err != nil {
			body = []byte("error reading body")
		}

		return *remote, fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	if err := json.NewDecoder(res.Body).Decode(&remote); err != nil {
		return *remote, err
	}

	return *remote, nil
}
