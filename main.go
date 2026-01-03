package main

import (
	"flag"
	"log"
	"echo_TCP_server/config"
	"echo_TCP_server/server"
)

func setupFlags(){
	flag.StringVar(&config.Host,"host","0.0.0.0","host for my server")
	flag.IntVar(&config.Port,"port",8500,"Port for my server")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Println("Setting up shivam server")
	server.RunSyncTCPServer()
}