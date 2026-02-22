package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Comment struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Author    string             `json:"author" bson:"author"`
	Message   string             `json:"message" bson:"message"`
	CreatedAt time.Time          `json:"createdAt" bson:"created_at"`
}

type CreateCommentRequest struct {
	Author  string `json:"author"`
	Message string `json:"message"`
}

var commentsCollection *mongo.Collection

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func connectMongo() (*mongo.Client, error) {
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	dbName := getEnv("MONGO_DB", "thaibev")
	collectionName := getEnv("MONGO_COLLECTION", "comments")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	commentsCollection = client.Database(dbName).Collection(collectionName)
	return client, nil
}

func main() {
	client, err := connectMongo()
	if err != nil {
		log.Fatalf("failed to connect mongo: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}()

	r := gin.Default()

	// Handle CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:4200"},
		AllowMethods: []string{"GET", "POST"},
		AllowHeaders: []string{"Origin", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	// Get all comments
	r.GET("/comments", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		cursor, err := commentsCollection.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch comments"})
			return
		}
		defer cursor.Close(ctx)

		comments := make([]Comment, 0)
		for cursor.Next(ctx) {
			var comment Comment
			if err := cursor.Decode(&comment); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode comments"})
				return
			}
			comments = append(comments, comment)
		}

		if err := cursor.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read comments"})
			return
		}

		c.JSON(http.StatusOK, comments)
	})

	// Create a new comment
	r.POST("/comments", func(c *gin.Context) {
		var req CreateCommentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if strings.TrimSpace(req.Author) == "" || strings.TrimSpace(req.Message) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "author and message are required"})
			return
		}

		newComment := Comment{
			Author:    req.Author,
			Message:   req.Message,
			CreatedAt: time.Now(),
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		result, err := commentsCollection.InsertOne(ctx, newComment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save comment"})
			return
		}

		if id, ok := result.InsertedID.(primitive.ObjectID); ok {
			newComment.ID = id
		}

		c.JSON(http.StatusCreated, newComment)
	})

	port := getEnv("PORT", "8080")
	_ = r.Run(":" + port)
}
