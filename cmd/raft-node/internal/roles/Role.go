package roles

import (
	"errors"
	"raft-based-kv/internal/enums"
)

type Roles interface {
	Start()
	Close()
}

func RoleFactory(r enums.Role) (Roles, error) {
	switch r {
	case enums.Leader:
		return LeaderRole{}, nil
	case enums.Candidate:
		return CandidateRole{}, nil
	case enums.Follower:
		return FollowerRole{}, nil
	default:
		return nil, errors.New("Unimplemented Role: No such role exists")
	}
}
