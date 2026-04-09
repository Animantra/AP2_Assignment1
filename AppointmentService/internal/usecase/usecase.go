package usecase

import (
	"context"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
)

type AppointmentUC interface {
	Create(ctx context.Context, appointment *domain.Appointment) error
	GetById(ctx context.Context, id string) (*domain.Appointment, error)
	GetAll(ctx context.Context) ([]*domain.Appointment, error)
	UpdateStatus(ctx context.Context, id string, newStatus domain.Status) error
}
