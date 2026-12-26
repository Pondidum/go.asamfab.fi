package main

import (
	"bytes"
	"fmt"
	"html/template"
)

func GenerateContent(links ...GoLink) (map[string]string, error) {

	tpl, err := template.ParseGlob("template_*.html")
	if err != nil {
		return nil, err
	}

	root, err := renderTemplate(tpl, "template_root.html", map[string]any{
		"Links": links,
	})
	if err != nil {
		return nil, err
	}

	files := map[string]string{
		"index.html": root,
	}

	for _, link := range links {

		content, err := renderTemplate(tpl, "template_library.html", link)
		if err != nil {
			return nil, err
		}
		files[link.Name+"/index.html"] = content
	}

	return files, nil
}

func renderTemplate(tpl *template.Template, name string, data any) (string, error) {
	buf := &bytes.Buffer{}
	if err := tpl.ExecuteTemplate(buf, name, data); err != nil {
		return "", err
	}

	return buf.String(), nil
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
