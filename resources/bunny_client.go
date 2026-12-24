package resources

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

func NewBunny() *BunnyClient {
	return &BunnyClient{
		Apikey: os.Getenv("BUNNY_APIKEY"),
		Url:    "https://api.bunny.net",
	}
}

type BunnyClient struct {
	Url    string
	Apikey string
}

func (bc *BunnyClient) Get[T any](path string) (T, error) {
	remote := new(T)

	u, err := url.Parse(bc.Url)
	if err != nil {
		return *remote, err
	}
	u.Path = path

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return *remote, err
	}

	req.Header.Add("AccessKey", bc.Apikey)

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
