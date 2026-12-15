package loggers

import (
	"log"
	"os"
	"raft-based-kv/internal/enums"
	"time"
)

var (
	Heartbeat        *log.Logger
	Raft             *log.Logger
	GRPC             *log.Logger
	RoleModification *log.Logger
)

func LogRoleModification(nodeName string, newRole enums.Role) {
	timestamp := time.DateTime
	RoleModification.Printf("{\"timestamp\": \"%v\", \"node_name\": \"%v\", \"role\": \"%v\", \"event_name\": \"role_modification\"}", timestamp, nodeName, newRole)
}

func HeartbeatError(nodeName string) {
	timestamp := time.DateTime
	Heartbeat.Printf("{\"timestamp\": \"%v\", \"node_name\": \"%v\", \"event_name\": \"Heartbeat_Transfer\", \"event_outcome\": \"Failed\"}", timestamp, nodeName)
}

func HeartbeatSuccess(nodeName string) {

	timestamp := time.DateTime
	Heartbeat.Printf("{\"timestamp\": \"%v\", \"node_name\": \"%v\", \"event_name\": \"Heartbeat_Transfer\", \"event_outcome\": \"Success\"}", timestamp, nodeName)
}

func Init() {
	err := os.MkdirAll("logs", 0755)
	if err != nil {
		log.Panicf("Unable to create the directory: %v", err)
	}
	raftFile, err := os.OpenFile("logs/RaftLogs.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 666)
	if err != nil {
		log.Panicf("Cannot Open Log File: %v", err)
	}

	HeartbeatFile, err := os.OpenFile("logs/HeartbeatLogs.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 666)
	if err != nil {
		log.Panicf("Cannot Open Log File: %v", err)
	}

	GRPCFile, err := os.OpenFile("logs/gRpcLogs.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 666)
	if err != nil {
		log.Panicf("Cannot Open Log File: %v", err)
	}

	RoleModFile, err := os.OpenFile("logs/RoleModifications.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 666)
	if err != nil {
		log.Panicf("Cannot Open Log File: %v", err)
	}
	Heartbeat = log.New(HeartbeatFile, "", 0)
	Raft = log.New(raftFile, "", 0)
	GRPC = log.New(GRPCFile, "[GRPC]", 0)
	RoleModification = log.New(RoleModFile, "", 0)
}
