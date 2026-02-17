package main

import (
	"exampleBot/service"
	"log"
)

func main() {

	ctx, cancel := service.InitConfiguration()
	defer cancel()

	err := service.Run(ctx)
	if err != nil {
		log.Fatal(err)
	}

}
