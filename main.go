package main

import (
	"github.com/HamzaAnis/spaceship-api/config"
	"github.com/HamzaAnis/spaceship-api/logger"
)

var (
	log = logger.Logger("main")
)

func init() {
	err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	log.Info(config.Cfg.Env)
}
