package repository

import (
	"context"
)

// Course đại diện cho khóa học
type Course struct {
	ID   string
	Name string
}

// CourseRepository định nghĩa giao diện thao tác dữ liệu cho khóa học
type CourseRepository interface {
	FindByID(ctx context.Context, id string) (*Course, error)
	Create(ctx context.Context, course *Course) error
}
