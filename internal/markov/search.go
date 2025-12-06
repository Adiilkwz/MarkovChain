package markov

import (
	"fmt"
	"strings"
)

func (m *MarkovChain) FindStartKey(words []string, userPrefix string) (string, error) {
	if userPrefix == "" {
		return strings.Join(words[:m.prefixLen], " "), nil
	}

	pWords := strings.Fields(userPrefix)
	if len(pWords) == 0 {
		return "", fmt.Errorf("Error: prefix not found in text")
	}

	found := false
	var startKey string

	for i := 0; i <= len(words)-len(pWords); i++ {
		match := true
		for j := 0; j < len(pWords); j++ {
			if words[i+j] != pWords[j] {
				match = false
				break
			}
		}

		if match {
			if i+m.prefixLen <= len(words) {
				startKey = strings.Join(words[i:i+m.prefixLen], " ")

				_, inChain := m.chain[startKey]
				if len(pWords) == m.prefixLen && !inChain {
					continue
				}

				found = true
				break
			}
		}
	}

	if !found {
		return "", fmt.Errorf("Error: prefix not found in text")
	}

	return startKey, nil
}
