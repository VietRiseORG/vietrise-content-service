package service

import (
	"context"

	"github.com/VietRiseORG/vietrise-content-service/internal/repository"
)

// CourseService xử lý logic nghiệp vụ cho khóa học
type CourseService interface {
	GetCourse(ctx context.Context, id string) (*repository.Course, error)
}

type courseServiceImpl struct {
	repo repository.CourseRepository
}

// NewCourseService tạo mới CourseService
func NewCourseService(repo repository.CourseRepository) CourseService {
	return &courseServiceImpl{
		repo: repo,
	}
}

func (s *courseServiceImpl) GetCourse(ctx context.Context, id string) (*repository.Course, error) {
	return s.repo.FindByID(ctx, id)
}
