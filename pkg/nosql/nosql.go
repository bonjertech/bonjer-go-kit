package nosql

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	"github.com/bonjertech/bonjer-go-kit/pkg/log"
	"go.mongodb.org/mongo-driver/mongo"
)

type NoSql struct {
	config      *config.Env
	log         *log.Logger
	MongoClient *mongo.Client
}

func NewNoSql(cfg *config.Env, log *log.Logger, mongoClient *mongo.Client) *NoSql {
	return &NoSql{
		config:      cfg,
		log:         log,
		MongoClient: mongoClient,
	}
}
