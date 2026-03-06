package main

import (
	"log"

	db "github.com/yarosurawu/tasks-service/internal/database"
	"github.com/yarosurawu/tasks-service/internal/task"
	transportgrpc "github.com/yarosurawu/tasks-service/internal/transport/grpc"
)

func main() {
	database, err := db.InitDB()
	repo := task.NewTaskRepository(database)
	svc := task.NewTaskService(repo)
	userClient, conn, err := transportgrpc.NewUserClient("localhost:50051")
	if err != nil {
		log.Fatalf("failed to connect to users: %v", err)
	}
	defer conn.Close()

	if err := transportgrpc.RunGRPC(svc, userClient); err != nil {
		log.Fatalf("Tasks gRPC server error: %v", err)
	}
}
