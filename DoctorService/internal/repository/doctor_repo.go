package repository

import (
	"context"
	"errors"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/domain"
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/repository/dao"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type doctorRepo struct {
	collection *mongo.Collection
}

func NewDoctorRepository(client *mongo.Client) *doctorRepo {
	return &doctorRepo{
		collection: client.Database("medical").Collection("doctors"),
	}
}

func (r *doctorRepo) Create(ctx context.Context, d *domain.Doctor) error {
	data := dao.FromDoctorDomain(d)
	_, err := r.collection.InsertOne(ctx, data)
	return err
}

func (r *doctorRepo) GetByID(ctx context.Context, id string) (*domain.Doctor, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}

	var doc dao.DoctorDoc
	filter := bson.M{"_id": objID}

	err = r.collection.FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, err
		}
		return nil, err
	}

	return doc.ToDomain(), nil
}

func (r *doctorRepo) GetAll(ctx context.Context) ([]*domain.Doctor, error) {
	var docs []*dao.DoctorDoc
	d, err := r.collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer d.Close(ctx)

	err = d.All(ctx, &docs)
	if err != nil {
		return nil, err
	}

	doctors := make([]*domain.Doctor, len(docs))
	for i, d := range docs {
		doctors[i] = d.ToDomain()
	}
	return doctors, err

}

func (r *doctorRepo) GetByEmail(ctx context.Context, email string) (*domain.Doctor, error) {
	var doc dao.DoctorDoc
	filter := bson.M{"email": email}

	err := r.collection.FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, err
		}
		return nil, err
	}

	return doc.ToDomain(), nil
}
