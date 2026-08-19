package repository

import (
	"context"
)

// Classroom đại diện cho lớp học
type Classroom struct {
	ID   string
	Name string
}

// ClassroomRepository định nghĩa giao diện thao tác dữ liệu cho lớp học
type ClassroomRepository interface {
	FindByID(ctx context.Context, id string) (*Classroom, error)
	Create(ctx context.Context, classroom *Classroom) error
}
