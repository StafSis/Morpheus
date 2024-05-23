package main

import (
	"fmt"

	"staf.com.br/morpheus/cli"
)

func main() {
	choice := cli.Home()
	fmt.Print(choice)
}
