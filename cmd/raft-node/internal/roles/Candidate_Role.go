package roles

import (
	"raft-based-kv/internal/enums"
	"raft-based-kv/internal/loggers"
	"raft-based-kv/internal/models"
	"raft-based-kv/internal/repo"
	"raft-based-kv/internal/service"
)

type CandidateRole struct {
}

func (c *CandidateRole) Close() {
}

func (c *CandidateRole) Start(config *models.Config, nrd *models.NodeRaftData, repo *repo.Repo) {
	loggers.LogRoleModification(config.NodeName, enums.Candidate)
	candidateService := service.NewCandidateService(config, nrd)
	candidateService.StartCandidateService()
}
