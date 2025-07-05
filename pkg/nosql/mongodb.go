package nosql

import (
	"context"
	"fmt"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (pkg *NoSql) ConnectDB(cfg *config.Env) (mongoClient *mongo.Client, err error) {
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s", cfg.MongodbHost, cfg.MongodbPort, cfg.MongodbUsername, cfg.MongodbPassword)
	mongoClient, err = mongo.Connect(context.TODO(), options.Client().ApplyURI(uri))
	if err != nil {
		return
	}
	defer func() {
		if err = mongoClient.Disconnect(context.TODO()); err != nil {
			return
		}
	}()

	return
}

func (pkg *NoSql) Collection(client *mongo.Client, databaseName, collectionName string) *mongo.Collection {
	return client.Database(databaseName).Collection(collectionName)
}

func (pkg *NoSql) FindDocument(coll *mongo.Collection, filter any, opts ...*options.FindOneOptions) (result any, err error) {
	err = coll.FindOne(context.TODO(), filter, opts...).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return
		}
		return
	}
	return
}

func (pkg *NoSql) FindMultipleDocuments(coll *mongo.Collection, filter any, opts ...*options.FindOptions) (results any, err error) {
	cursor, err := coll.Find(context.TODO(), filter, opts...)
	if err != nil {
		return
	}

	if err = cursor.All(context.TODO(), &results); err != nil {
		return
	}
	return
}

func (pkg *NoSql) InsertDocument(coll *mongo.Collection, document any, opts ...*options.InsertOneOptions) (result *mongo.InsertOneResult, err error) {
	result, err = coll.InsertOne(context.TODO(), document)
	if err != nil {
		return
	}
	return
}

func (pkg *NoSql) InsertMultipleDocuments(coll *mongo.Collection, documents []any, opts ...*options.InsertManyOptions) (result *mongo.InsertManyResult, err error) {
	result, err = coll.InsertMany(context.TODO(), documents)
	if err != nil {
		return
	}
	return
}

func (pkg *NoSql) UpdateDocument(coll *mongo.Collection, filter any, update any, opts ...*options.UpdateOptions) (result *mongo.UpdateResult, err error) {
	result, err = coll.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return
	}
	return
}

func (pkg *NoSql) UpdateMultipleDocuments(coll *mongo.Collection, filter any, update any, opts ...*options.UpdateOptions) (result *mongo.UpdateResult, err error) {
	result, err = coll.UpdateMany(context.TODO(), filter, update)
	if err != nil {
		return
	}
	return
}

func (pkg *NoSql) ReplaceDocument(coll *mongo.Collection) (err error) {
	return
}

func (pkg *NoSql) DeleteDocument(coll *mongo.Collection) (err error) {
	return
}

func (pkg *NoSql) DeleteMultipleDocuments(coll *mongo.Collection) (err error) {
	return
}

func (pkg *NoSql) PerformBulkOperations(coll *mongo.Collection) (err error) {
	return
}

func (pkg *NoSql) MonitorDataChanges(coll *mongo.Collection) (err error) {
	return
}

func (pkg *NoSql) CountDocuments(coll *mongo.Collection, filter any, opts ...*options.CountOptions) (count int64, err error) {
	count, err = coll.CountDocuments(context.TODO(), filter)
	if err != nil {
		return
	}
	return
}
