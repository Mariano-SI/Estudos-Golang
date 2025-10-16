// Fetch exibe o conteudo encontrado em cada url especificada
package main

import (
	"fmt"       // pacote para formatar e imprimir textos
	"io/ioutil" // pacote para ler dados de streams (como o corpo da resposta HTTP)
	"net/http"  // pacote para fazer requisições HTTP
	"os"        // pacote para acessar argumentos e manipular o sistema operacional
	"strings"
)

func main() {
	// percorre todos os argumentos passados na linha de comando (ignorando o primeiro, que é o nome do programa)
	for _, url := range os.Args[1:] {

		// faz uma requisição HTTP GET para a URL informada
		if !strings.HasPrefix(url, "https://") {
			url = "https://" + url
			fmt.Println("URL formatada", url)
		}
		resp, err := http.Get(url)

		// verifica se houve erro ao tentar acessar a URL
		if err != nil {
			// imprime o erro no stderr (saída de erro padrão)
			fmt.Fprintf(os.Stderr, "Fetch: %v\n", err)
			// encerra o programa com código de erro 1
			os.Exit(1)
		}

		// lê todo o corpo da resposta (resp.Body) e armazena em 'b'
		status := resp.Status
		b, err := ioutil.ReadAll(resp.Body)
		// fecha o corpo da resposta para liberar recursos de rede
		resp.Body.Close()

		// verifica se ocorreu algum erro durante a leitura do corpo da resposta
		if err != nil {
			// imprime o erro no stderr, indicando qual URL causou o problema
			fmt.Fprintf(os.Stderr, "Fetch: reading %s: %v\n", url, err)
		}

		// imprime o conteúdo retornado pela requisição (geralmente HTML)
		fmt.Printf("%s", b)
		fmt.Println("Status:", status)
	}
}
