package transportgrpc

import (
	"fmt"
	"net"

	taskpb "github.com/yarosurawu/project-protos/proto/task"
	userpb "github.com/yarosurawu/project-protos/proto/user"
	"github.com/yarosurawu/tasks-service/internal/task"
	"google.golang.org/grpc"
)

func RunGRPC(svc task.ServiceInterface, uc userpb.UserServiceClient) error {
	lis, _ := net.Listen("tcp", ":50052")
	grpcSrv := grpc.NewServer()
	handler := NewHandler(svc, uc)
	taskpb.RegisterTaskServiceServer(grpcSrv, handler)

	fmt.Println("gRPC Server is listening on :50052...")

	if err := grpcSrv.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}
