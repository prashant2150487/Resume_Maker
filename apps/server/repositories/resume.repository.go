package repositories

import (
	"context"
	"resume-maker/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ResumeRepository struct {
	Collection *mongo.Collection
}

func NewResumeRepository(db *mongo.Database) *ResumeRepository {
	return &ResumeRepository{
		Collection: db.Collection("resumes"),
	}
}

func (r *ResumeRepository) FindAll(
	ctx context.Context,
	userID bson.ObjectID,
	skip int64,
	limit int64,
) ([]models.Resume, error) {
	filter := bson.M{"user_id": userID}
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(skip).
		SetLimit(limit)

	cursor, err := r.Collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var resumes []models.Resume
	if err := cursor.All(ctx, &resumes); err != nil {
		return nil, err
	}

	return resumes, nil
}

func (r *ResumeRepository) Create(
	ctx context.Context,
	resume *models.Resume,
) error {
	_, err := r.Collection.InsertOne(ctx, resume)
	return err

}
