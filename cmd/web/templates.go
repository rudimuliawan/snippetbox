package main

import (
	"html/template"
	"path/filepath"
	"time"

	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
	"github.com/rudimuliawan/snippetbox/internal/models"
)

type templateData struct {
	CurrentYear int
	Snippet     models.Snippet
	Snippets    []models.Snippet
	Form        any
	Flash       string
}

func humanDate(t time.Time) string {
	return t.Format("02 Jan 2006 at 15:04")
}

var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplateRenderer() (multitemplate.Renderer, error) {
	r := multitemplate.NewRenderer()

	base := "./assets/html/base.tmpl"
	pages, err := filepath.Glob("./assets/html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}

	partials, err := filepath.Glob("./assets/html/partials/*.tmpl")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		files := []string{base}
		files = append(files, partials...)
		files = append(files, page)

		name := filepath.Base(page)
		r.AddFromFilesFuncs(name, functions, files...)
	}

	return r, nil
}

func (app *application) render(c *gin.Context, status int, page string, data templateData) {
	c.HTML(status, page, data)
}
