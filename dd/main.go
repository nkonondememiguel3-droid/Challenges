package main

import (
	"fmt"
	"log"
	"os"

	commandparser "ccdd/command_parser"
	"ccdd/engine"
)

func main() {
	cfg, err := commandparser.Parse(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	engine, err := engine.NewEngine(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if len(os.Args) == 2 && os.Args[1] == "--help" {
		fmt.Println("This is the help of the utility tool.")
		os.Exit(0)
	}

	if err := engine.Run(); err != nil {
		log.Fatal(err)
	}


}
