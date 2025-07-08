package nosql

import (
	"context"
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

const (
	defaultTimeout     = 10 * time.Second
	defaultMaxPoolSize = 100
	defaultMinPoolSize = 10
	defaultMaxIdleTime = 30 * time.Minute
	defaultPingTimeout = 5 * time.Second
)

func ConnectDB(cfg *config.Env) (*mongo.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configuration cannot be nil")
	}

	// Construct MongoDB URI
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s",
		cfg.MongodbUsername,
		cfg.MongodbPassword,
		cfg.MongodbHost,
		cfg.MongodbPort,
	)

	// Set client options
	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(defaultMaxPoolSize).
		SetMinPoolSize(defaultMinPoolSize).
		SetMaxConnIdleTime(defaultMaxIdleTime).
		SetConnectTimeout(defaultTimeout).
		SetServerSelectionTimeout(defaultTimeout)

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Verify connection
	pingCtx, pingCancel := context.WithTimeout(context.Background(), defaultPingTimeout)
	defer pingCancel()

	if err = client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return client, nil
}

// Collection returns a handle for a MongoDB collection
func (pkg *NoSql) Collection(databaseName, collectionName string) *mongo.Collection {
	return pkg.MongoClient.Database(databaseName).Collection(collectionName)
}

// FindOne finds a single document
func (pkg *NoSql) FindOne(ctx context.Context, coll *mongo.Collection, filter interface{}, result interface{}, opts ...*options.FindOneOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}

	err := coll.FindOne(ctx, filter, opts...).Decode(result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fmt.Errorf("document not found: %w", err)
		}
		return fmt.Errorf("failed to find document: %w", err)
	}
	return nil
}

// Find finds multiple documents
func (pkg *NoSql) Find(ctx context.Context, coll *mongo.Collection, filter interface{}, results interface{}, opts ...*options.FindOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}

	cursor, err := coll.Find(ctx, filter, opts...)
	if err != nil {
		return fmt.Errorf("failed to execute find: %w", err)
	}
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			pkg.log.Logrus.Error("failed to close cursor: %v", err)
		}
	}()

	if err = cursor.All(ctx, results); err != nil {
		return fmt.Errorf("failed to decode results: %w", err)
	}
	return nil
}

// InsertOne inserts a single document
func (pkg *NoSql) InsertOne(ctx context.Context, coll *mongo.Collection, document interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.InsertOne(ctx, document, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to insert document: %w", err)
	}
	return result, nil
}

// InsertMany inserts multiple documents
func (pkg *NoSql) InsertMany(ctx context.Context, coll *mongo.Collection, documents []interface{}, opts ...*options.InsertManyOptions) (*mongo.InsertManyResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.InsertMany(ctx, documents, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to insert documents: %w", err)
	}
	return result, nil
}

// UpdateOne updates a single document
func (pkg *NoSql) UpdateOne(ctx context.Context, coll *mongo.Collection, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.UpdateOne(ctx, filter, update, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}
	return result, nil
}

// UpdateMany updates multiple documents
func (pkg *NoSql) UpdateMany(ctx context.Context, coll *mongo.Collection, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.UpdateMany(ctx, filter, update, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to update documents: %w", err)
	}
	return result, nil
}

// ReplaceOne replaces a single document
func (pkg *NoSql) ReplaceOne(ctx context.Context, coll *mongo.Collection, filter interface{}, replacement interface{}, opts ...*options.ReplaceOptions) (*mongo.UpdateResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.ReplaceOne(ctx, filter, replacement, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to replace document: %w", err)
	}
	return result, nil
}

// DeleteOne deletes a single document
func (pkg *NoSql) DeleteOne(ctx context.Context, coll *mongo.Collection, filter interface{}, opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.DeleteOne(ctx, filter, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to delete document: %w", err)
	}
	return result, nil
}

// DeleteMany deletes multiple documents
func (pkg *NoSql) DeleteMany(ctx context.Context, coll *mongo.Collection, filter interface{}, opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.DeleteMany(ctx, filter, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to delete documents: %w", err)
	}
	return result, nil
}

// BulkWrite performs bulk operations
func (pkg *NoSql) BulkWrite(ctx context.Context, coll *mongo.Collection, operations []mongo.WriteModel, opts ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	result, err := coll.BulkWrite(ctx, operations, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to perform bulk operations: %w", err)
	}
	return result, nil
}

// CountDocuments counts documents matching the filter
func (pkg *NoSql) CountDocuments(ctx context.Context, coll *mongo.Collection, filter interface{}, opts ...*options.CountOptions) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	count, err := coll.CountDocuments(ctx, filter, opts...)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}
	return count, nil
}

// Watch monitors changes in the collection
func (pkg *NoSql) Watch(ctx context.Context, coll *mongo.Collection, pipeline interface{}, opts ...*options.ChangeStreamOptions) (*mongo.ChangeStream, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	stream, err := coll.Watch(ctx, pipeline, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to watch collection: %w", err)
	}
	return stream, nil
}

// Close disconnects the MongoDB client
func (pkg *NoSql) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if pkg.MongoClient != nil {
		if err := pkg.MongoClient.Disconnect(ctx); err != nil {
			return fmt.Errorf("failed to disconnect MongoDB client: %w", err)
		}
	}
	return nil
}

// HealthCheck verifies the MongoDB connection
func (pkg *NoSql) HealthCheck(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if pkg.MongoClient == nil {
		return fmt.Errorf("MongoDB client is not initialized")
	}

	if err := pkg.MongoClient.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("MongoDB ping failed: %w", err)
	}
	return nil
}

// CreateIndex creates an index on the collection
func (pkg *NoSql) CreateIndex(ctx context.Context, coll *mongo.Collection, keys interface{}, opts *options.IndexOptions) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	indexModel := mongo.IndexModel{
		Keys:    keys,
		Options: opts,
	}

	name, err := coll.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return "", fmt.Errorf("failed to create index: %w", err)
	}
	return name, nil
}

// Aggregate performs aggregation operations
func (pkg *NoSql) Aggregate(ctx context.Context, coll *mongo.Collection, pipeline interface{}, result interface{}, opts ...*options.AggregateOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}

	cursor, err := coll.Aggregate(ctx, pipeline, opts...)
	if err != nil {
		return fmt.Errorf("failed to execute aggregation: %w", err)
	}
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			pkg.log.Logrus.Error("failed to close cursor: %v", err)
		}
	}()

	if err := cursor.All(ctx, result); err != nil {
		return fmt.Errorf("failed to decode aggregation results: %w", err)
	}
	return nil
}
