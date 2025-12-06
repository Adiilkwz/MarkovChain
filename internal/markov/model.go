package markov

type MarkovChain struct {
	chain     map[string][]string
	prefixLen int
}

func NewMarkovChain(prefixLen int) *MarkovChain {
	return &MarkovChain{
		chain:     make(map[string][]string),
		prefixLen: prefixLen,
	}
}
