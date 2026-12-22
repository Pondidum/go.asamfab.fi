package resources

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var ErrNotFound = errors.New("Not Found")

func get[T any](apikey string, url string) (T, error) {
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

func put(apikey string, url string, content []byte) error {
	req, err := http.NewRequest("PUT", url, bytes.NewReader(content))
	if err != nil {
		return err
	}

	req.Header.Add("AccessKey", apikey)
	req.Header.Add("Content-Type", "application/octet-stream")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, err := io.ReadAll(res.Body)
		if err != nil {
			body = []byte("error reading body")
		}

		return fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	return nil
}

func del(apikey string, url string) error {
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Add("AccessKey", apikey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, err := io.ReadAll(res.Body)
		if err != nil {
			body = []byte("error reading body")
		}

		return fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	return nil
}
