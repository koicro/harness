// Command sync は会員の CSV を読み、件数を表示する。
package main

import (
	"fmt"
	"log"
	"os"

	"example.com/members/importer"
)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	res, err := importer.Import(f)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("imported %d members\n", res.Count)
}
