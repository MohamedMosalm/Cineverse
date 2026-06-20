package database

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Client *mongo.Client = DBInstance()
)

func DBInstance() *mongo.Client {
	err := godotenv.Load(".env")
	if err != nil {
		log.Panicln("Warning: unable to find .env file")
	}

	URI := os.Getenv("MONGO_URI")

	if URI == "" {
		log.Fatal("MONGO_URI not set in environment variables")
	}

	clientOptions := options.Client().ApplyURI(URI)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
	}
	return client
}

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")
	if err != nil {
		log.Panicln("Warning: unable to find .env file")
	}

	databaseName := os.Getenv("DB_NAME")
	if databaseName == "" {
		log.Fatal("DB_NAME not set in environment variables")
	}

	collection := Client.Database(databaseName).Collection(collectionName)
	return collection
}
