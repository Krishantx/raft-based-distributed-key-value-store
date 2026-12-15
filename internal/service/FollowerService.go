package service

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"raft-based-kv/internal/enums"
	"raft-based-kv/internal/models"
)

func NewFollowerService(config *models.Config, nodeRaftData *models.NodeRaftData) FollowerService {

	TimerOps := make(chan enums.TimerOperations)
	return FollowerService{
		config:       config,
		NodeRaftData: nodeRaftData,
		TimerOps:     TimerOps,
	}
}

type FollowerService struct {
	config       *models.Config
	TimerOps     chan enums.TimerOperations
	NodeRaftData *models.NodeRaftData
}

func (this *FollowerService) StartElectionTimer() {
	fmt.Println("Election Timer Started")
	duration := time.Duration(rand.Intn(5000-3000)+3000) * time.Millisecond
	log.Printf("Timer set for period: %v", duration)
	timer := time.NewTimer(duration)
	for this.config.Role == enums.Follower {
		select {
		//case 1: Leader did not send a Heartbeat, start voting.
		case <-timer.C:
			this.config.Role = enums.Candidate

		case a := <-this.TimerOps:
			if a == enums.STOP {
				timer.Stop()
			} else if a == enums.RESET {
				timer.Reset(duration)
			}
		}
	}
}
