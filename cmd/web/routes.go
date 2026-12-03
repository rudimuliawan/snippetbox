package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *application) router() (http.Handler, error) {
	router := gin.New()

	router.NoRoute(app.notFound)

	renderer, err := newTemplateRenderer()
	if err != nil {
		return nil, err
	}
	router.HTMLRender = renderer

	_ = router.SetTrustedProxies(nil)
	router.Use(app.recoverPanic(), app.logRequest(), commonHeaders())

	router.StaticFS("/static", http.Dir("./assets/static"))
	router.GET("/", app.home)

	snippets := router.Group("/snippets")
	snippets.GET("/view/:id", app.snippetView)
	snippets.GET("/create", app.snippetCreate)
	snippets.POST("/create", app.snippetCreatePost)

	return router, nil
}
