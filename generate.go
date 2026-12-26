package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
)

func GenerateContent(links ...GoLink) (map[string]string, error) {

	libraryTemplate, err := readTemplate("template_library.html")
	if err != nil {
		return nil, err
	}

	rootTemplate, err := readTemplate("template_root.html")
	if err != nil {
		return nil, err
	}

	root, err := renderTemplate(rootTemplate, map[string]any{
		"Links": links,
	})
	if err != nil {
		return nil, err
	}

	files := map[string]string{
		"index.html": root,
	}

	for _, link := range links {

		content, err := renderTemplate(libraryTemplate, link)
		if err != nil {
			return nil, err
		}
		files[link.Name+"/index.html"] = content
	}

	return files, nil
}

func renderTemplate(tpl *template.Template, data any) (string, error) {
	buf := &bytes.Buffer{}
	if err := tpl.Execute(buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func readTemplate(name string) (*template.Template, error) {

	content, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}

	tpl, err := template.New(".").Parse(string(content))
	if err != nil {
		return nil, err
	}

	return tpl, nil
}

type GoLink struct {
	Name     string
	GitUrl   string
	ViewDir  string
	ViewFile string
}

func GithubLink(owner string, name string) GoLink {
	repo := fmt.Sprintf("https://github.com/%s/%s", owner, name)
	return GoLink{
		Name:     name,
		GitUrl:   repo,
		ViewDir:  repo + "/tree/main{/dir}",
		ViewFile: repo + "/blob/main{/dir}/{file}#L{line}",
	}
}
