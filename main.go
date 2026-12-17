package main

import (
	_ "embed"

	"github.com/CurtisNewbie/ticketbox/internal/server"
)

//go:embed conf.yml
var embeddedConf string

func main() {
	server.BootstrapServer(embeddedConf)
}
