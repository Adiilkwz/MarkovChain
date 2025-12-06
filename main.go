package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"markovchain/internal/markov"
)

func main() {
	wPtr := flag.Int("w", 100, "Number of maximum words")
	pPtr := flag.String("p", "", "Starting prefix")
	lPtr := flag.Int("l", 2, "Prefix length")

	flag.Usage = func() {
		fmt.Println("Markov Chain text generator.")
		fmt.Println("")
		fmt.Println("Usage:")
		fmt.Println("  markovchain [-w <N>] [-p <S>] [-l <N>]")
		fmt.Println("  markovchain --help")
		fmt.Println("")
		fmt.Println("Options:")
		fmt.Println("  --help  Show this screen.")
		fmt.Println("  -w N    Number of maximum words")
		fmt.Println("  -p S    Starting prefix")
		fmt.Println("  -l N    Prefix length")
	}

	flag.Parse()

	if *wPtr <= 0 || *wPtr > 10000 {
		fmt.Println("Error: invalid number of words")
		return
	}
	if *lPtr < 1 || *lPtr > 5 {
		fmt.Println("Error: invalid prefix length")
		return
	}

	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Println("Error: no input text")
		return
	}

	contentBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Error: no input text")
		return
	}
	text := string(contentBytes)

	words := strings.Fields(text)
	if len(words) == 0 {
		fmt.Println("Error: no input text")
		return
	}

	if len(words) < *lPtr {
		fmt.Println("Error: input text is too short for algorithm")
		return
	}

	mc := markov.NewMarkovChain(*lPtr)

	mc.Build(words)

	startKey, err := mc.FindStartKey(words, *pPtr)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	result := mc.Generate(startKey, *wPtr)
	fmt.Println(result)
}
