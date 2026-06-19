package main

import (
	"fmt"
	"os"

	"github.com/jumon000/dbackup/dbackup/cmd"
)

func main() {

	err := cmd.Execute()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error", err)
		os.Exit(1)
	}
}
