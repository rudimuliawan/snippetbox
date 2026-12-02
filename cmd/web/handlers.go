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
	Expires              int    `form:"expires,default=365"`
	validators.Validator `form:"-"`
}

func (app *application) home(c *gin.Context) {
	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(c, err)
		return
	}

	data := app.newTemplateData()
	data.Snippets = snippets
	app.render(c, http.StatusOK, "home.tmpl", data)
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
			app.serverError(c, err)
		}
		return
	}

	flash, err := c.Cookie("flash")
	if err == nil {
		c.SetCookie("flash", "", -1, "/", "", false, true)
	}

	data := app.newTemplateData()
	data.Snippet = snippet
	data.Flash = flash
	app.render(c, http.StatusOK, "view.tmpl", data)
}

func (app *application) snippetCreate(c *gin.Context) {
	data := app.newTemplateData()
	data.Form = SnippetCreateForm{
		Expires: 365,
	}

	app.render(c, http.StatusOK, "create.tmpl", data)
}

func (app *application) snippetCreatePost(c *gin.Context) {
	var form SnippetCreateForm

	err := c.ShouldBind(&form)
	if err != nil {
		app.clientError(c, http.StatusBadRequest)
		return
	}

	form.CheckField(validators.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validators.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters")
	form.CheckField(validators.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validators.PermittedValue(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")

	if !form.IsValid() {
		data := app.newTemplateData()
		data.Form = form

		app.render(c, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(c, err)
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("flash", "Snippet successfully created!", 30, "/", "", false, true)

	c.Redirect(http.StatusSeeOther, fmt.Sprintf("/snippets/view/%d", id))
}
