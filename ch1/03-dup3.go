package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	counts := make(map[string]int)         // declarei um map com chaves string e valor int
	for _, filename := range os.Args[1:] { // li os args da cli e tentei abrir arquivos com os nomes indicados
		data, err := ioutil.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dpu3: %v\n", err)
			continue
		}

		lines := strings.Split(string(data), "\n")

		for _, line := range lines { // li todas as linhas do arquivo e lhes separei apos isso percorri as linhas incrementando a chave correspondente a cada aparição
			counts[line]++
		}
	}

	for line, n := range counts { // apos isso percorro meu map e logo as linhas que apareceram mais de uma x
		if n > 1 {
			fmt.Printf("%d\t%s\n", n, line)
		}
	}

}
