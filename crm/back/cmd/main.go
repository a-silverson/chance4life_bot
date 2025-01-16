package main

import (
	"crm/internal/handlers"
	"crm/internal/serives"
	"crm/internal/server"
	"crm/internal/storage/pg"
)

func main() {
	pgInst, err := pg.New(pg.Creds{})
	if err != nil {
		panic(err)
	}
	serivesInst := serives.New(pgInst)
	handlers := handlers.New(serivesInst)
	server := server.New(handlers)
	server.Start()
}
