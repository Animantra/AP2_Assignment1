package repository

import (
	"context"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"
)

type DoctorRepository interface {
	Create(ctx context.Context, doctor *domain.Doctor) error
	GetByID(ctx context.Context, id string) (*domain.Doctor, error)
	GetByEmail(ctx context.Context, email string) (*domain.Doctor, error)
	GetAll(ctx context.Context) ([]*domain.Doctor, error)
}
