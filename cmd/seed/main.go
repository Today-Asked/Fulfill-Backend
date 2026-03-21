package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Today-Asked/Fulfill-Backend/internal/infra"
)

func main() {
	ctx := context.Background()

	env, err := infra.NewEnv()
	if err != nil {
		log.Fatal(err)
	}

	logger := infra.NewLogger(env)
	db, err := infra.NewDatabase(logger, env)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Stop(ctx)

	if err := db.Start(ctx); err != nil {
		log.Fatal(err)
	}

	if err := infra.RunSeed(ctx, db); err != nil {
		log.Fatal(err)
	}

	fmt.Fprintln(os.Stdout, "database schema and seed applied")
}
