package main

import (
	"load-balancer-backend/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
