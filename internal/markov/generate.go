package markov

import (
	"math/rand"
	"strings"
)

func (m *MarkovChain) Generate(startKey string, maxWords int) string {
	var output []string
	startWords := strings.Fields(startKey)
	output = append(output, startWords...)

	currentKey := startKey

	for len(output) < maxWords {
		suffixes, ok := m.chain[currentKey]

		// Dead end check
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

	if maxWords > len(output) {
		maxWords = len(output)
	}

	finalOutput := output[:maxWords]
	return strings.Join(finalOutput, " ")
}
