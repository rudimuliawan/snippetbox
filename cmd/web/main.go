package main

import (
	"log/slog"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func run() error {
	cfg := loadConfig()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, err := openDB(string(cfg.dsn))
	if err != nil {
		return err
	}
	defer db.Close()

	app, err := newApplication(cfg, logger, db)
	if err != nil {
		return err
	}

	return app.serve()
}

func main() {
	err := run()
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
