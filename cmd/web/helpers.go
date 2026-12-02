package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (app *application) serverError(c *gin.Context, err error) {
	var (
		method = c.Request.Method
		uri    = c.Request.URL.RequestURI()
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri)
	c.AbortWithStatus(http.StatusInternalServerError)
}

func (app *application) clientError(c *gin.Context, status int) {
	c.AbortWithStatus(status)
}

func (app *application) newTemplateData() templateData {
	return templateData{
		CurrentYear: time.Now().Year(),
	}
}
