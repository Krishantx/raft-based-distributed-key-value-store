package main

import (
	"log"

	"raft-based-kv/cmd/raft-node/internal/roles"
	"raft-based-kv/internal/loggers"
	models "raft-based-kv/internal/models"
	"raft-based-kv/internal/repo"
	service "raft-based-kv/internal/service"
)

func main() {
	loggers.Init()
	offset_repo := repo.New_Offset_Repository()
	repo := repo.NewRepository()
	service.NewStartUpService(repo, offset_repo).ModifyCurrentStateToLatestLog()
	config := models.Config{}
	config.Init()
	nodeRaftData := models.NodeRaftData{}
	nodeRaftData.Init()
	for i := 0; i < offset_repo.TotalItems(); i++ {
		log.Printf("Index: %v, Offset: %v", i, offset_repo.GetOffset(uint64(i)))
	}

	for {
		role, err := roles.RoleFactory(config.Role)
		if err != nil {
			log.Fatalf("ERR: %v", err)
		}
		role.Start(&config, &nodeRaftData, repo)
		role.Close()
	}
}
