package main

import (
	"database/sql"
	"html/template"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/alexedwards/scs/mysqlstore"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/form/v4"
	"github.com/rudimuliawan/snippetbox/internal/models"
)

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

type application struct {
	router         *gin.Engine
	logger         *slog.Logger
	snippets       *models.SnippetModel
	templateCache  map[string]*template.Template
	formDecoder    *form.Decoder
	sessionManager *scs.SessionManager
	config         config
}

func (app *application) Run() {
	app.loadConfigs()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	
	db, err := openDB(string(app.config.dsn))
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	sessionManager := scs.New()
	sessionManager.Store = mysqlstore.New(db)
	sessionManager.Lifetime = 12 * time.Hour

	router := gin.Default()
	app.router = router
	app.logger = logger
	app.snippets = &models.SnippetModel{DB: db}
	app.templateCache = templateCache
	app.formDecoder = form.NewDecoder()
	app.sessionManager = sessionManager

	app.logger.Info("Starting server", "addr", app.config.address)

	app.RegisterRoutes()
	err = app.router.Run(app.config.address)
	if err != nil {
		log.Fatal(err)
	}
}
