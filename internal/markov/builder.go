package markov

import "strings"

func (m *MarkovChain) Build(words []string) {
	for i := 0; i < len(words)-m.prefixLen; i++ {
		key := strings.Join(words[i:i+m.prefixLen], " ")
		suffix := words[i+m.prefixLen]
		m.chain[key] = append(m.chain[key], suffix)
	}
}
