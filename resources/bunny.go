package resources

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

var ErrNotFound = errors.New("Not Found")

func get(apikey string, path string) ([]byte, error) {
	url := fmt.Sprintf("https://api.bunny.net/%s", path)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", apikey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	return body, nil
}
