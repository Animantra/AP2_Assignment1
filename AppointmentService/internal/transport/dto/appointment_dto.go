package dto

import (
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
)

type AppointmentDTO struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	DoctorID    string `json:"doctor_id" binding:"required"`
}

func (r *AppointmentDTO) ToDomain() *domain.Appointment {
	return &domain.Appointment{
		Title:       r.Title,
		Description: r.Description,
		DoctorID:    r.DoctorID,
		Status:      domain.StatusNew,
	}
}

type AppointmentResponse struct {
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func FromDomain(a *domain.Appointment) *AppointmentResponse {
	return &AppointmentResponse{
		Title:     a.Title,
		Status:    string(a.Status),
		CreatedAt: a.CreatedAt,
	}
}
