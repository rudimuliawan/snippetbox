package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rudimuliawan/snippetbox/internal/models"
	"github.com/rudimuliawan/snippetbox/internal/validators"
)

type SnippetCreateForm struct {
	Title                string `form:"title"`
	Content              string `form:"content"`
	Expires              int    `form:"expires"`
	validators.Validator `form:"-"`
}

func (app *application) home(c *gin.Context) {
	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(c.Writer, c.Request, err)
		return
	}

	data := app.newTemplateData(c.Request)
	data.Snippets = snippets
	err = app.render(c.Writer, c.Request, http.StatusOK, "home.tmpl", data)
	if err != nil {
		app.serverError(c.Writer, c.Request, err)
	}
}

func (app *application) snippetView(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		http.NotFound(c.Writer, c.Request)
		return
	}

	snippet, err := app.snippets.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNoRecord):
			http.NotFound(c.Writer, c.Request)
		default:
			app.serverError(c.Writer, c.Request, err)
		}
		return
	}

	data := app.newTemplateData(c.Request)
	data.Snippet = snippet
	err = app.render(c.Writer, c.Request, http.StatusOK, "view.tmpl", data)
	if err != nil {
		app.serverError(c.Writer, c.Request, err)
	}
}

func (app *application) snippetCreate(c *gin.Context) {
	data := app.newTemplateData(c.Request)
	data.Form = SnippetCreateForm{
		Expires: 365,
	}

	err := app.render(c.Writer, c.Request, http.StatusOK, "create.tmpl", data)
	if err != nil {
		app.serverError(c.Writer, c.Request, err)
	}
}

func (app *application) snippetCreatePost(c *gin.Context) {
	var form SnippetCreateForm

	err := app.decodePostForm(c.Request, &form)
	if err != nil {
		app.clientError(c.Writer, http.StatusBadRequest)
		return
	}

	form.CheckField(validators.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validators.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters")
	form.CheckField(validators.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validators.PermittedValue(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")

	if !form.IsValid() {
		data := app.newTemplateData(c.Request)
		data.Form = form

		err = app.render(c.Writer, c.Request, http.StatusUnprocessableEntity, "create.tmpl", data)
		if err != nil {
			app.serverError(c.Writer, c.Request, err)
		}
		return
	}

	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(c.Writer, c.Request, err)
		return
	}

	app.sessionManager.Put(c.Request.Context(), "flash", "Snippet created")

	http.Redirect(c.Writer, c.Request, fmt.Sprintf("/snippets/view/%d", id), http.StatusSeeOther)
}
