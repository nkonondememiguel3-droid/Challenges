package main

import (
	"fmt"
	"log"
	"os"

	commandparser "ccdd/command_parser"
	"ccdd/engine"
)

/*
read an input from the commandline (if=stdin), parse the input as key,value pair, check to see if the key is in the
global list of keys, if it is execute its logic otherwise raise an error and stop the execution.
*/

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
