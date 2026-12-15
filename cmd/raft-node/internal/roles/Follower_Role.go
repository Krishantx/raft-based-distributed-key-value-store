package roles

import (
	"log"
	"raft-based-kv/internal/controller"
	"raft-based-kv/internal/enums"
	"raft-based-kv/internal/loggers"
	"raft-based-kv/internal/models"
	"raft-based-kv/internal/repo"
	"raft-based-kv/internal/service"
)

type FollowerRole struct {
	followerController *controller.FollowerController
}

func (l *FollowerRole) Close() {
	l.followerController.Close()
}

func (l *FollowerRole) Start(config *models.Config, nrd *models.NodeRaftData, repo *repo.Repo) {
	loggers.LogRoleModification(config.NodeName, enums.Follower)
	followerService := service.NewFollowerService(config, nrd)
	var err error
	l.followerController, err = controller.NewFollowerController(&followerService)
	if err != nil {
		log.Printf("Unable to create the HTTP Controller: %v", err)
	}
	go l.followerController.StartFollowerController()
	followerService.StartElectionTimer()
}
