
// exibe todos os argumentos pasados por linha de comando
package main

import (
	"fmt"
	"os"
)

func main() {
	for index, arg  := range os.Args[1:] {
		fmt.Println(index, arg)

	}
}