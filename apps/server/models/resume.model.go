package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Resume struct {
	ID           bson.ObjectID    `bson:"_id,omitempty" json:"id"`
	UserID       bson.ObjectID    `bson:"user_id" json:"user_id"`
	Title        string           `bson:"title" json:"title"`
	PersonalInfo map[string]any   `bson:"personal_info" json:"personal_info"`
	Skills       []string         `bson:"skills" json:"skills"`
	Experience   []map[string]any `bson:"experience" json:"experience"`
	Education    []map[string]any `bson:"education" json:"education"`
	Projects     []map[string]any `bson:"projects" json:"projects"`
	CreatedAt    time.Time        `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time        `bson:"updated_at" json:"updated_at"`
}
