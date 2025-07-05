package nosql

import (
	"github.com/bonjertech/bonjer-gokit/pkg/config"

	"go.mongodb.org/mongo-driver/mongo"
)

type NoSql struct {
	config      *config.Env
	MongoClient *mongo.Client
}

func NewNoSql(cfg *config.Env, mongoClient *mongo.Client) *NoSql {
	return &NoSql{
		config:      cfg,
		MongoClient: mongoClient,
	}
}
