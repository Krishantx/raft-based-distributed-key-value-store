package roles

import "log"

type LeaderRole struct {
}

func (l LeaderRole) Close() {
	log.Printf("Closing Leader Role")
}

func (l LeaderRole) Start() {
	log.Printf("Starting Leader Role")
}
