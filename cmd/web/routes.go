package main

import (
	"net/http"
)

func (app *application) RegisterRoutes() {
	app.router.Use(app.recoverPanic())
	app.router.Use(commonHeaders())
	app.router.Use(app.logRequest())

	app.router.StaticFS("/static", http.Dir("./assets/static"))
	app.router.GET("/", app.home)

	snippetsRouter := app.router.Group("/snippets")
	snippetsRouter.GET("/view/:id", app.snippetView)
	snippetsRouter.GET("/create", app.snippetCreate)
	snippetsRouter.POST("/create", app.snippetCreatePost)
}
