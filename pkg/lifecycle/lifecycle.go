package lifecycle

import (
	"context"
	"os"
	"time"

	"github.com/igorpereiravaz/golang-test/pkg/logger"
	"golang.org/x/sync/errgroup"
)

func New(ctx context.Context, name string, onStart, onStop func(ctx context.Context) error) {
	lifeCtx, cancel := context.WithCancel(ctx)

	go func() {
		c := make(chan os.Signal, 1)

		sig := <-c
		logger.Logger.Infof("received signal %s. starting shutdown...", sig.String())
		cancel()
	}()

	g, gCtx := errgroup.WithContext(lifeCtx)

	g.Go(func() error {
		<-gCtx.Done()

		logger.Logger.Infof("Initiating gradeful shtdown for %s", name)

		stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer stopCancel()

		err := onStop(stopCtx)

		return err
	})

	if err := g.Wait(); err != nil {
		logger.Logger.Errorf("Shutdown completed with error from %s: %s", name, err)
	} else {
		logger.Logger.Infof("Shutdown completed successfully for %s", name)
	}

}
