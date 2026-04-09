package dto

import "github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"

type DoctorDTO struct {
	FullName       string `json:"full_name" binding:"required"`
	Specialization string `json:"specialization" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
}

func (r *DoctorDTO) ToDomain() *domain.Doctor {
	return &domain.Doctor{
		FullName:       r.FullName,
		Specialization: r.Specialization,
		Email:          r.Email,
	}
}

type DoctorResponse struct {
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

func FromDoctorDomain(d *domain.Doctor) *DoctorResponse {
	return &DoctorResponse{
		FullName:       d.FullName,
		Specialization: d.Specialization,
		Email:          d.Email,
	}
}
