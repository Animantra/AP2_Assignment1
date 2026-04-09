package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/repository"
)

type AppointmentUseCase struct {
	repo repository.AppointmentRepository
}

func NewAppointmentUseCase(repo repository.AppointmentRepository) *AppointmentUseCase {
	return &AppointmentUseCase{
		repo: repo}
}

func (uc *AppointmentUseCase) Create(ctx context.Context, appointment *domain.Appointment) error {
	if appointment.Title == "" {
		return errors.New("title is required")
	}
	if appointment.DoctorID == "" {
		return errors.New("doctor id is required")
	}

	appointment.Status = domain.StatusNew

	appointment.CreatedAt = time.Now()

	return uc.repo.Create(ctx, appointment)
}

func (uc *AppointmentUseCase) GetById(ctx context.Context, id string) (*domain.Appointment, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *AppointmentUseCase) GetAll(ctx context.Context) ([]*domain.Appointment, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *AppointmentUseCase) UpdateStatus(ctx context.Context, id string, newStatus domain.Status) error {
	appointment, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if !newStatus.IsValid() {
		return errors.New("invalid status value")
	}
	if appointment.Status == domain.StatusDone {
		return errors.New("cannot change status of a completed appointment")
	}

	now := time.Now()
	appointment.UpdatedAt = &now
	return uc.repo.UpdateStatus(ctx, id, newStatus)
}
