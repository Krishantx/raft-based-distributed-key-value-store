package roles

import "log"

type CandidateRole struct {
}

func (c CandidateRole) Close() {
	log.Printf("Closing Candidate Role")
}

func (c CandidateRole) Start() {
	log.Printf("Starting Candidate Role")
}
