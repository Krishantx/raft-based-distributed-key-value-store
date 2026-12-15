package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"raft-based-kv/internal/enums"
	"raft-based-kv/internal/models"
	pb "raft-based-kv/proto"

	grpc "google.golang.org/grpc"
	insecure "google.golang.org/grpc/credentials/insecure"
)

type CandidateService struct {
	config *models.Config
	nrd    *models.NodeRaftData
}

func NewCandidateService(config *models.Config, nrd *models.NodeRaftData) CandidateService {
	return CandidateService{
		config: config,
		nrd:    nrd,
	}
}

func (this *CandidateService) getVoteFromFollwer(nodeHostname string, req *pb.NodeInfo) (*pb.Vote, error) {
	addr := nodeHostname + ":" + "50051"
	if addr != this.config.NodeName+":50051" {
		err := errors.New("")
		log.Printf("Sending a gRPC request to:  %v", addr)
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("Failed to connect : %s: %v", addr, err)
			return &pb.Vote{
				Vote: false,
			}, nil
		}
		client := pb.NewVotingServiceClient(conn)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		res, err := client.StartVoting(ctx, req)
		if err != nil {
			log.Printf("Error invoking function Start Voting : %v", err)
		}
		return res, err
	}
	return &pb.Vote{
		Vote: true,
	}, nil
}

func (this *CandidateService) StartCandidateService() {

	log.Println("=========Candidate Service Started=========")

	this.nrd.IncrementTerm()
	req := &pb.NodeInfo{
		Term: int32(this.nrd.GetTerm()),
		Log:  int32(this.nrd.GetIndex()),
	}

	voteResponse := [5]bool{}

	var wg sync.WaitGroup
	wg.Add(5)
	//Gather Votes
	for i := 1; i <= 5; i++ {
		nodeHostname := "raft-node-" + strconv.Itoa(i)
		go func() {
			res, err := this.getVoteFromFollwer(nodeHostname, req)
			if err != nil {
				log.Printf("Error recieving vote from node %v : %v", i, err)
				voteResponse[i-1] = false
			} else {
				voteResponse[i-1] = res.Vote
			}
			wg.Done()
		}()
	}
	wg.Wait()
	voteCount := this.countVotes(&voteResponse)
	this.config.Role = this.getRoleFromVoteCount(voteCount)
}

func (this *CandidateService) getRoleFromVoteCount(voteCount int) enums.Role {
	if voteCount > 2 {
		// Become Leader
		fmt.Println("Became Leader")
		return enums.Leader
	} else {
		fmt.Println("Become Follower")
		return enums.Follower
	}
}
func (this *CandidateService) countVotes(voteResponse *[5]bool) int {
	voteCount := 1
	for i := 0; i < 5; i++ {
		if voteResponse[i] == true {
			voteCount++
		}
	}
	return voteCount
}
