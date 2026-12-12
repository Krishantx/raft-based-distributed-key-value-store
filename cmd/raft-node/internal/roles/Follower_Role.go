package roles

import "log"

type FollowerRole struct {
}

func (l FollowerRole) Close() {
	log.Printf("Stopping Follower Role")
	// Stop Election Timer
	// Stop Follower Controller
}

func (l FollowerRole) Start() {
	log.Printf("Starting Follower Role")

	// Start Election Timer
	// Start Follower Controller
}
