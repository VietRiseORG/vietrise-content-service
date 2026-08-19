package postgres

import (
	"context"
	"errors"

	"github.com/VietRiseORG/vietrise-content-service/internal/repository"
)

type courseRepoImpl struct{}

// NewCourseRepository tạo mới CourseRepository
func NewCourseRepository() repository.CourseRepository {
	return &courseRepoImpl{}
}

func (r *courseRepoImpl) FindByID(ctx context.Context, id string) (*repository.Course, error) {
	return nil, errors.New("chưa được implement")
}

func (r *courseRepoImpl) Create(ctx context.Context, course *repository.Course) error {
	return errors.New("chưa được implement")
}
