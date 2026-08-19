package repository

import (
	"context"
)

// Module đại diện cho học phần
type Module struct {
	ID       string
	CourseID string
	Name     string
}

// ModuleRepository định nghĩa giao diện thao tác dữ liệu cho học phần
type ModuleRepository interface {
	FindByID(ctx context.Context, id string) (*Module, error)
	Create(ctx context.Context, module *Module) error
}
