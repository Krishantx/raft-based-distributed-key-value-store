package roles

import (
	"log"
	"raft-based-kv/internal/controller"
	"raft-based-kv/internal/models"
	"raft-based-kv/internal/repo"
	"raft-based-kv/internal/service"
)

type FollowerRole struct {
	followerController *controller.FollowerController
}

func (l FollowerRole) Close() {
	log.Printf("Stopping Follower Role")
	// Stop Election Timer
	// Stop Follower Controller
}

func (l FollowerRole) Start(config *models.Config, nrd *models.NodeRaftData, repo *repo.Repo) {
	log.Printf("Starting Follower Role")
	// Start Election Timer
	followerService := service.NewFollowerService(config, nrd)
	followerService.StartElectionTimer()
	// Start Follower Controller
	var err error
	l.followerController, err = controller.NewFollowerController(&followerService)
	if err != nil {
		log.Printf("Unable to create the HTTP Controller: %v", err)
	}
	l.followerController.StartFollowerController()
	if err != nil {
		log.Printf("Unable to start the HTTP controller: %v", err)
	}
}
