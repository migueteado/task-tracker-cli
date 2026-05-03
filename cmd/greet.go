package cmd

import (
	"flag"
	"fmt"
)

func Greet(args []string) {
	fs := flag.NewFlagSet("greet", flag.ExitOnError)
	name := fs.String("name", "World", "Name to greet")
	fs.Parse(args)
	fmt.Printf("Hello, %s!\n", *name)
}
