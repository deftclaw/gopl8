package main

import (
	"fmt"
	"lib"	
	"os"
)
 
func main() {
	content, err := os.ReadFile("MALK")
	if lib.Check(err, true) { return }

	config, err := lib.Configure()
	if lib.Check(err, true) { return }

	fmt.Printf("Level: %s\n", config.Log.Level)
	fmt.Printf("Outfile: %s\n", config.Log.Outfile)
	fmt.Printf("PlainText: %s", string(content))
}
