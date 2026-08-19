package postgres

import (
	"context"
	"errors"

	"github.com/VietRiseORG/vietrise-content-service/internal/repository"
)

type classroomRepoImpl struct{}

// NewClassroomRepository tạo mới ClassroomRepository
func NewClassroomRepository() repository.ClassroomRepository {
	return &classroomRepoImpl{}
}

func (r *classroomRepoImpl) FindByID(ctx context.Context, id string) (*repository.Classroom, error) {
	return nil, errors.New("chưa được implement")
}

func (r *classroomRepoImpl) Create(ctx context.Context, classroom *repository.Classroom) error {
	return errors.New("chưa được implement")
}
