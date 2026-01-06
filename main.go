package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"ankerit/scanner"
)

func main() {
	path := flag.String("path", ".", "Path to scan")
	flag.Parse()

	result := scanner.Run(*path)

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

