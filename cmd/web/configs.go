package main

import "flag"

type config struct {
	address string
	dsn     Secret
}

func (app *application) loadConfigs() {
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "", "Database connection string")

	flag.Parse()

	app.config = config{
		address: *addr,
		dsn:     Secret(*dsn),
	}
}
