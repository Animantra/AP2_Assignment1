package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/client"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/repository/dao"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AppointmentRepo struct {
	collection   *mongo.Collection
	doctorClient *client.DoctorClient
}

func NewAppointmentRepository(db *mongo.Client, dc *client.DoctorClient) *AppointmentRepo {
	return &AppointmentRepo{
		collection:   db.Database("appointments").Collection("appointments"),
		doctorClient: dc,
	}
}

func (r *AppointmentRepo) Create(ctx context.Context, d *domain.Appointment) error {
	exists, err := r.doctorClient.CheckExists(ctx, d.DoctorID)

	if err != nil {
		return errors.New("doctor verification service is currently unavailable, please try again later")
	}
	if !exists {
		return errors.New("cannot create appointment: doctor not found")
	}

	data := dao.FromAppointmentDomain(d)
	_, err = r.collection.InsertOne(ctx, data)
	return err
}

func (r *AppointmentRepo) GetByID(ctx context.Context, id string) (*domain.Appointment, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}
	var doc dao.AppointmentDoc
	filter := bson.M{"_id": objID}

	err = r.collection.FindOne(ctx, filter).Decode(&doc)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return doc.ToDomain(), nil

}

func (r *AppointmentRepo) GetAll(ctx context.Context) ([]*domain.Appointment, error) {
	var docs []*dao.AppointmentDoc
	d, err := r.collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer d.Close(ctx)

	err = d.All(ctx, &docs)
	if err != nil {
		return nil, err
	}

	Appointments := make([]*domain.Appointment, len(docs))
	for i, d := range docs {
		Appointments[i] = d.ToDomain()
	}
	return Appointments, err

}

func (r *AppointmentRepo) UpdateStatus(ctx context.Context, id string, newStatus domain.Status) error {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	filter := bson.M{"_id": objID}

	update := bson.M{
		"$set": bson.M{
			"status":     string(newStatus),
			"updated_at": time.Now(),
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("appointment not found")
	}

	return nil
}
