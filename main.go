package main

import (
	"context"
	"log"
	"net/http"
	"qqpan/cmd"

	"golang.org/x/sync/errgroup"
)

func main() {
	g, ctx := errgroup.WithContext(context.Background())

	ready := make(chan struct{})
	cmd.CreateGin(g, ctx, ready)
	<-ready
	log.Println("Server Run!")

	loginready := make(chan struct{})
	cmd.NewLogin(loginready)
	<-loginready

	fileready := make(chan struct{})
	cmd.FileList(fileready)
	<-fileready

	cmd.Close()

	if err := g.Wait(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Fatal Error: %v", err)
	}
}
