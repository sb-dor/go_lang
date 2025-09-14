package main

import (
	"golearning"
	"log"
)

func main() {
	srv := new(golearning.Server)
	if err := srv.Start("8080"); err != nil {
		log.Fatal("Error occurred %s", err.Error())
	}
}
