package cmd

import (
	"context"
	"log"
	"net/http"
	"qqpan/router"
	"time"

	"golang.org/x/sync/errgroup"
)

var (
	ginCancel context.CancelFunc
	ginServer *http.Server
)

func CreateGin(g *errgroup.Group, ctx context.Context, ready chan<- struct{}) {
	ctx, ginCancel = context.WithCancel(ctx)
	g.Go(func() error {
		router := router.InitRouter()
		srv := &http.Server{Addr: ":37824", Handler: router}

		go func() {
			<-ctx.Done()
			log.Println("HTTP server shutting down...")
			timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Shutdown(timeoutCtx); err != nil {
				log.Printf("HTTP server shutdown failed: %v", err)
			}
		}()
		close(ready)
		log.Println("HTTP server started on :37824")
		return srv.ListenAndServe()
	})
}
