package roles

import (
	"errors"

	"raft-based-kv/internal/enums"
	"raft-based-kv/internal/models"
	"raft-based-kv/internal/repo"
)

var UnimplementedRoleErr = errors.New("Unimplemented Role: No such role exists")

type Roles interface {
	Start(*models.Config, *models.NodeRaftData, *repo.Repo)
	Close()
}

func RoleFactory(r enums.Role) (Roles, error) {
	switch r {
	case enums.Leader:
		return &LeaderRole{}, nil
	case enums.Candidate:
		return &CandidateRole{}, nil
	case enums.Follower:
		return &FollowerRole{}, nil
	default:
		return nil, UnimplementedRoleErr
	}
}
