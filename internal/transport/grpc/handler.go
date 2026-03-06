package transportgrpc

import (
	"context"
	"fmt"

	taskpb "github.com/yarosurawu/project-protos/proto/task"
	userpb "github.com/yarosurawu/project-protos/proto/user"
	"github.com/yarosurawu/tasks-service/internal/task"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	svc        task.ServiceInterface
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

func NewHandler(svc task.ServiceInterface, uc userpb.UserServiceClient) *Handler {
	return &Handler{svc: svc, userClient: uc}
}

func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	if _, err := h.userClient.GetUser(ctx, &userpb.User{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}
	UserIdUint := uint(req.UserId)

	t, err := h.svc.CreateTask(task.Task{UserID: &UserIdUint, Task: req.Title})
	if err != nil {
		return nil, err
	}

	return &taskpb.CreateTaskResponse{Task: &taskpb.Task{Id: uint32(t.ID), Title: t.Task, IsDone: t.IsDone, UserId: uint32(*t.UserID)}}, nil
}

func (h *Handler) ListTaskByUser(ctx context.Context, req *taskpb.ListTasksByUserRequest) (*taskpb.ListTasksByUserResponse, error) {
	tasks, err := h.svc.GetTasksForUser(uint(req.UserId))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get tasks for user %d: %v", req.UserId, err)
	}

	var pbTasks []*taskpb.Task

	for _, t := range tasks {
		pbTasks = append(pbTasks, &taskpb.Task{
			Id:     uint32(t.ID),
			Title:  t.Task,
			IsDone: t.IsDone,
			UserId: uint32(*t.UserID),
		})
	}

	return &taskpb.ListTasksByUserResponse{
		Tasks: pbTasks,
	}, nil
}

func (h *Handler) GetTask(ctx context.Context, req *taskpb.Task) (*taskpb.Task, error) {
	t, err := h.svc.GetTaskByID(uint(req.Id))
	if err != nil {
		return nil, err
	}

	return &taskpb.Task{Id: uint32(t.ID), Title: t.Task, IsDone: t.IsDone, UserId: uint32(*t.UserID)}, nil
}

func (h *Handler) ListTasks(ctx context.Context, req *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	tasks, err := h.svc.GetAllTasks()
	if err != nil {
		return nil, err
	}

	var pbTasks []*taskpb.Task
	for _, t := range tasks {
		pbTasks = append(pbTasks, &taskpb.Task{Id: uint32(t.ID), Title: t.Task, IsDone: t.IsDone, UserId: uint32(*t.UserID)})
		fmt.Printf("user id: %v \n", *t.UserID)
	}

	return &taskpb.ListTasksResponse{Tasks: pbTasks}, nil
}

func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.UpdateTaskRequest) (*taskpb.UpdateTaskResponse, error) {
	if req.Task == nil {
		return nil, status.Errorf(codes.InvalidArgument, "task field is required")
	}

	existingTask, err := h.svc.GetTaskByID(uint(req.Task.Id))
	if err != nil {
		return nil, err
	}

	existingTask.IsDone = req.Task.IsDone

	if _, err := h.svc.UpdateTask(existingTask); err != nil {
		return nil, err
	}

	return &taskpb.UpdateTaskResponse{
		Task: &taskpb.Task{Id: uint32(existingTask.ID), Title: existingTask.Task, IsDone: existingTask.IsDone, UserId: uint32(*existingTask.UserID)},
	}, nil
}

func (h *Handler) DeleteTask(ctx context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	if err := h.svc.DeleteTask(uint(req.Id)); err != nil {
		return nil, err
	}
	return &taskpb.DeleteTaskResponse{Success: true}, nil
}
