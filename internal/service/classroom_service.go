package service

import (
	"context"

	"github.com/VietRiseORG/vietrise-content-service/internal/repository"
)

// ClassroomService xử lý logic nghiệp vụ cho lớp học
type ClassroomService interface {
	GetClassroom(ctx context.Context, id string) (*repository.Classroom, error)
}

type classroomServiceImpl struct {
	repo repository.ClassroomRepository
}

// NewClassroomService tạo mới ClassroomService
func NewClassroomService(repo repository.ClassroomRepository) ClassroomService {
	return &classroomServiceImpl{
		repo: repo,
	}
}

func (s *classroomServiceImpl) GetClassroom(ctx context.Context, id string) (*repository.Classroom, error) {
	return s.repo.FindByID(ctx, id)
}
