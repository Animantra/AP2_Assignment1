package usecase

import (
	"context"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"
)

type DoctorUC interface {
	Create(ctx context.Context, doctor *domain.Doctor) error
	GetById(ctx context.Context, id string) (*domain.Doctor, error)
	GetAll(ctx context.Context) ([]*domain.Doctor, error)
}
