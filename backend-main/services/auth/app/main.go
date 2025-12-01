package main

import "log"

func main() {
	err := initConfig()
	if err != nil {
		log.Fatal(err)
	}

	_, err = initGRPCServer()
	if err != nil {
		log.Fatal(err)
	}

}
