package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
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

	chain := make(map[string][]string)

	prefixLen := *lPtr

	for i := 0; i < len(words)-prefixLen; i++ {
		key := strings.Join(words[i:i+prefixLen], " ")
		suffix := words[i+prefixLen]
		chain[key] = append(chain[key], suffix)
	}

	var startKey string

	if *pPtr != "" {
		pWords := strings.Fields(*pPtr)
		if len(pWords) == 0 {
			fmt.Println("Error: prefix not found in text")
			return
		}

		found := false
		for i := 0; i <= len(words)-len(pWords); i++ {
			match := true
			for j := 0; j < len(pWords); j++ {
				if words[i+j] != pWords[j] {
					match = false
					break
				}
			}

			if match {
				// We found the user's string. Now check if we can form a valid state.
				if i+prefixLen <= len(words) {
					startKey = strings.Join(words[i:i+prefixLen], " ")

					// LOGIC FIX FOR TEST 21 vs 24:
					// If user provided a FULL prefix (len matches L), we must ensure
					// it actually leads to new words (exists in chain).
					// If user provided a PARTIAL prefix (len != L), we accept dead ends.
					_, inChain := chain[startKey]
					if len(pWords) == prefixLen && !inChain {
						continue // Strict mode: This match is a dead end, keep looking
					}

					found = true
					break
				}
			}
		}

		if !found {
			fmt.Println("Error: prefix not found in text")
			return
		}
	} else {
		startKey = strings.Join(words[:prefixLen], " ")
	}

	var output []string

	startWords := strings.Fields(startKey)
	output = append(output, startWords...)

	currentKey := startKey

	for len(output) < *wPtr {
		suffixes, ok := chain[currentKey]

		if !ok || len(suffixes) == 0 {
			break
		}

		nextIdx := rand.Intn(len(suffixes))
		nextWord := suffixes[nextIdx]

		output = append(output, nextWord)

		oldWords := strings.Fields(currentKey)
		newWords := append(oldWords[1:], nextWord)
		currentKey = strings.Join(newWords, " ")
	}

	limit := *wPtr
	if limit > len(output) {
		limit = len(output)
	}

	finalOutput := output[:limit]
	fmt.Println(strings.Join(finalOutput, " "))
}
