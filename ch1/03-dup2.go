//dp exibe o texto de toda linha que aparecer mais de uma vez em um arquivo

package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	counts := make(map[string]map[string]int)
	files := os.Args[1:]

	if len(files) == 0 {
		countLines(os.Stdin, counts, "stdin")
	} else {
		for _, arg := range files {
			f, err := os.Open(arg)

			if err != nil {
				fmt.Fprintf(os.Stderr, "dup2: %v\n", err)
				continue
			}
			countLines(f, counts, arg)
			f.Close()
		}
	}

	for line, fileCounts := range counts {
		total := 0
		for _, n := range fileCounts {
			total += n
		}

		if total > 1 {
			fmt.Printf("%d\t%s\t[", total, line)
			first := true
			for filename := range fileCounts {
				if !first {
					fmt.Print(", ")
				}
				fmt.Print(filename)
				first = false
			}
			fmt.Println("]")
		}
	}
}

func countLines(f *os.File, counts map[string]map[string]int, filename string) {
	input := bufio.NewScanner(f)
	for input.Scan() {
		line := input.Text()
		if counts[line] == nil {
			counts[line] = make(map[string]int)
		}
		counts[line][filename]++
	}
}
