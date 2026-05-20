package main

import (
	"context"
	"flag"
	"log"

	"github.com/1garo/runner/internal/app"
)

func main() {
	mode := flag.String("mode", "serve", "runtime mode: serve, worker, or all")
	flag.Parse()

	if err := app.Run(context.Background(), *mode); err != nil {
		log.Fatal(err)
	}
}
