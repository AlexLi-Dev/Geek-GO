package main

import (
	"log"

	"github.com/AlexLi-Dev/webook/ioc"
)

func main() {
	server, err := ioc.InitApp()
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
