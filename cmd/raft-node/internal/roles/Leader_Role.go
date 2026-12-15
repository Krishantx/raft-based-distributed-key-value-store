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

type LeaderRole struct {
}

func (l *LeaderRole) Close() {
	log.Printf("Closing Leader Role")
}

func (l *LeaderRole) Start(config *models.Config, nrd *models.NodeRaftData, repo *repo.Repo) {
	loggers.LogRoleModification(config.NodeName, enums.Leader)
	// 1. Start Leader Controller
	service := service.NewLeaderService(config, nrd, repo)
	controller := controller.NewLeaderController(&service)
	go controller.StartLeaderController()
	// 2. Send periodic heartbeats
	service.HeartbeatLoop()
}
