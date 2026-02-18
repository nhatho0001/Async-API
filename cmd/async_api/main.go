package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"github.com/manager/async_api/api"
	"github.com/manager/async_api/config"
	"github.com/manager/async_api/store"
)

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Stdout, os.Args); err != nil {
		fmt.Printf("Error : %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, arg []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatal("Not get cofig nesscessary for setup!")
	}
	db, err := store.ConnectDB(cfg)
	if err != nil {
		log.Fatal("Not connect to database")
	}
	apiServer := api.New(cfg, db)
	apiServer.Start(ctx)
	return nil
}
