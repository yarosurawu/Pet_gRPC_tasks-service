package task

type ServiceInterface interface {
	CreateTask(taskToCreate Task) (Task, error)
	GetAllTasks() ([]Task, error)
	GetTaskByID(id uint) (Task, error)
	GetTasksForUser(userID uint) ([]Task, error)
	UpdateTask(whatToUpdate Task) (Task, error)
	DeleteTask(id uint) error
}

type structService struct {
	repo RepositoryInterface
}

func NewTaskService(r RepositoryInterface) ServiceInterface {
	return &structService{repo: r}
}

func (s *structService) GetAllTasks() ([]Task, error) {
	return s.repo.GetAllTasks()
}

func (s *structService) GetTaskByID(id uint) (Task, error) {
	return s.repo.GetTaskByID(id)
}

func (s *structService) GetTasksForUser(userID uint) ([]Task, error) {
	tasks, err := s.repo.GetTasksByUserID(userID)

	if err != nil {
		return []Task{}, err
	}

	return tasks, nil
}

func (s *structService) CreateTask(taskToCreate Task) (Task, error) {

	if err := s.repo.CreateTask(&taskToCreate); err != nil {
		return taskToCreate, err
	}

	return taskToCreate, nil
}

func (s *structService) UpdateTask(whatToUpdate Task) (Task, error) {
	postTask, err := s.repo.GetTaskByID(whatToUpdate.ID)
	if err != nil {
		return postTask, err
	}

	postTask = Task{
		ID:     whatToUpdate.ID,
		Task:   whatToUpdate.Task,
		IsDone: whatToUpdate.IsDone,
		UserID: postTask.UserID,
	}

	if err := s.repo.UpdateTask(postTask); err != nil {
		return Task{}, err
	}

	return postTask, nil
}

func (s *structService) DeleteTask(id uint) error {
	return s.repo.DeleteTask(id)
}
