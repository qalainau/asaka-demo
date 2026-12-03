package main

import (
	laravel "go.laravel.com"

	"github.com/qalainau/asaka-demo/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
