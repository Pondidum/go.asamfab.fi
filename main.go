package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path"
)

func main() {
	if err := run(os.Args[:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	apikey := os.Getenv("BUNNY_STORAGE_APIKEY")

	projects := map[string]string{
		"lab": "https://github.com/pondidum/lab",
	}

	tpl, err := template.New(".").Parse(indexTemplate)
	if err != nil {
		return err
	}
	for name, githubUrl := range projects {
		b := &bytes.Buffer{}
		fields := map[string]any{
			"Name":      name,
			"GithubUrl": githubUrl,
		}

		if err := tpl.Execute(b, fields); err != nil {
			return err
		}

		filepath := path.Join(name, "index.html")

		if apikey == "" {
			fmt.Println("Would have uploaded to", filepath)
			fmt.Println(b.String())
			continue
		}

		if err := upload(apikey, filepath, b); err != nil {
			return err
		}

		fmt.Printf("Uploaded %s\n", name)
	}

	return nil
}

func upload(apikey string, filepath string, content io.Reader) error {
	url := fmt.Sprintf("https://se.storage.bunnycdn.com/go-asamfab-fi/%s", filepath)

	req, err := http.NewRequest("PUT", url, content)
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

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode != http.StatusCreated {
		return fmt.Errorf("Error uploading: %s", string(body))
	}

	return nil
}

const indexTemplate = `<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <meta name="go-import" content="go.asamfab.fi/{{ .Name }} git {{ .GithubUrl }}">
    <meta name="go-source" content="go.asamfab.fi/{{ .Name }} {{ .GithubUrl }} {{ .GithubUrl }}/tree/main{/dir} {{ .GithubUrl }}/blob/main{/dir}/{file}#L{line}">
  </head>
  <body>
  </body>
</html>`
