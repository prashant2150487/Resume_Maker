package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var DB *mongo.Database
var MongoClient *mongo.Client

func ConnectDatabase() {
	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DATABASE")

	if uri == "" || dbName == "" {
		log.Fatal("MongoDB configuration missing")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	client, err := mongo.Connect(
		options.Client().ApplyURI(uri),
	)
	if err != nil {
		log.Fatal("MongoDB connection error:", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatal("MongoDB ping error:", err)
	}

	MongoClient = client
	DB = client.Database(dbName)

	log.Println("MongoDB connected successfully")
}

func DisconnectDatabase() {
	if MongoClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := MongoClient.Disconnect(ctx); err != nil {
		log.Println("MongoDB disconnect error:", err)
	}
}
