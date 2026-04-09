package dao

import (
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type DoctorDoc struct {
	ID             bson.ObjectID `bson:"_id,omitempty"`
	FullName       string        `bson:"full_name"`
	Specialization string        `bson:"specialization"`
	Email          string        `bson:"email"`
}

type PopulatedDoctorDoc struct {
	ID             bson.ObjectID `bson:"_id"`
	FullName       string        `bson:"full_name"`
	Specialization string        `bson:"specialization"`
	Email          string        `bson:"email"`
}

func FromDoctorDomain(g *domain.Doctor) *DoctorDoc {
	doc := &DoctorDoc{
		FullName:       g.FullName,
		Specialization: g.Specialization,
		Email:          g.Email,
	}
	if oid, err := bson.ObjectIDFromHex(g.ID); err == nil {
		doc.ID = oid
	}

	return doc
}

func (d DoctorDoc) ToDomain() *domain.Doctor {
	doctor := &domain.Doctor{
		ID:             d.ID.Hex(),
		FullName:       d.FullName,
		Specialization: d.Specialization,
		Email:          d.Email,
	}

	return doctor
}
