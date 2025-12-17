package main

import (
	"event-aggregator-gorgany/pkg/provider"

	"github.com/gorganyio/gorgany/app"
)

func main() {
	bootstrapper := provider.NewBootstrapper()
	consoleApp := app.NewConsoleApp(bootstrapper)
	consoleApp.Run()
}
