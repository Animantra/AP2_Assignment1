package dao

import (
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AppointmentDoc struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	Title       string        `bson:"title"`
	Description string        `bson:"description"`
	DoctorID    string        `bson:"doctor_id"`
	Status      string        `bson:"status"`
	CreatedAt   time.Time     `bson:"created_at"`
	UpdatedAt   *time.Time    `bson:"updated_at"`
}

func FromAppointmentDomain(a *domain.Appointment) *AppointmentDoc {
	doc := &AppointmentDoc{
		Title:       a.Title,
		Description: a.Description,
		DoctorID:    a.DoctorID,
		Status:      string(a.Status),
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}

	if oid, err := bson.ObjectIDFromHex(a.ID); err == nil {
		doc.ID = oid
	}

	return doc
}

func (d AppointmentDoc) ToDomain() *domain.Appointment {
	return &domain.Appointment{
		ID:          d.ID.Hex(),
		Title:       d.Title,
		Description: d.Description,
		DoctorID:    d.DoctorID,
		Status:      domain.Status(d.Status),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}
