package resources

import (
	"bytes"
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

func (bc *BunnyClient) createRequest(method string, path string, body io.Reader) (*http.Request, error) {
	u, err := url.Parse(bc.Url)
	if err != nil {
		return nil, err
	}
	u.Path = path

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", bc.Apikey)
	return req, nil
}

func (bc *BunnyClient) Get[T any](path string) (T, error) {
	remote := new(T)

	req, err := bc.createRequest("GET", path, nil)
	if err != nil {
		return *remote, nil
	}

	body, err := doRequest(req)
	if err != nil {
		return *remote, err
	}
	defer body.Close()

	if err := json.NewDecoder(body).Decode(&remote); err != nil {
		return *remote, err
	}

	return *remote, nil
}

func (bc *BunnyClient) Post(path string, object any) error {

	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(object); err != nil {
		return err
	}

	req, err := bc.createRequest("POST", path, buf)
	if err != nil {
		return err
	}

	req.Header.Add("Content-Type", "application/json")

	body, err := doRequest(req)
	if err != nil {
		return err
	}
	defer body.Close()

	s, _ := io.ReadAll(body)
	fmt.Println(string(s))

	return nil
}

func doRequest(req *http.Request) (io.ReadCloser, error) {
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			body = []byte("error reading body")
		}

		return nil, fmt.Errorf("Error %v: %s", res.Status, string(body))
	}

	return res.Body, nil
}
