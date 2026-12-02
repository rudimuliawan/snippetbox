package main

import "flag"

type config struct {
	address string
	dsn     Secret
}

func loadConfig() config {
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "", "Database connection string")

	flag.Parse()

	return config{
		address: *addr,
		dsn:     Secret(*dsn),
	}
}
