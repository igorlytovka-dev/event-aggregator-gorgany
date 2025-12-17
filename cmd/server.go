package main

import (
	"event-aggregator-gorgany/pkg/provider"

	"github.com/gorganyio/gorgany/app"
)

func main() {
	bootstrapper := provider.NewBootstrapper()
	serverApp := app.NewServerApp(bootstrapper)
	serverApp.Run()
}
