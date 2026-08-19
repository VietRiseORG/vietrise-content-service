package postgres

import (
	"context"
	"errors"

	"github.com/VietRiseORG/vietrise-content-service/internal/repository"
)

type moduleRepoImpl struct{}

// NewModuleRepository tạo mới ModuleRepository
func NewModuleRepository() repository.ModuleRepository {
	return &moduleRepoImpl{}
}

func (r *moduleRepoImpl) FindByID(ctx context.Context, id string) (*repository.Module, error) {
	return nil, errors.New("chưa được implement")
}

func (r *moduleRepoImpl) Create(ctx context.Context, module *repository.Module) error {
	return errors.New("chưa được implement")
}
