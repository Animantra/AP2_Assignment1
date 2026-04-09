package usecase

import (
	"context"
	"errors"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/repository"
)

type DoctorUseCase struct {
	repo repository.DoctorRepository
}

func NewDoctorUseCase(repo repository.DoctorRepository) *DoctorUseCase {
	return &DoctorUseCase{
		repo: repo,
	}
}

func (uc *DoctorUseCase) Create(ctx context.Context, doctor *domain.Doctor) error {
	if doctor.FullName == "" {
		return errors.New("full name is required")
	}

	if doctor.Email == "" {
		return errors.New("email is required")
	}

	existing, _ := uc.repo.GetByEmail(ctx, doctor.Email)
	if existing != nil {
		return errors.New("email must be unique")
	}

	return uc.repo.Create(ctx, doctor)
}

func (uc *DoctorUseCase) GetById(ctx context.Context, id string) (*domain.Doctor, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *DoctorUseCase) GetAll(ctx context.Context) ([]*domain.Doctor, error) {
	return uc.repo.GetAll(ctx)
}
