package mongo

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DB struct {
	DB *mongo.Client
}

func (m *DB) Connect(url *string) error {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().ApplyURI(*url).SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return err
	}

	if err := client.Ping(context.TODO(), nil); err != nil {
		return err
	}

	m.DB = client

	return nil
}

func (m *DB) Disconnect() {
	err := m.DB.Disconnect(context.TODO())
	if err != nil {
		log.Fatal(err)
	}
}

func (m *DB) GetCollection(name string) *mongo.Collection {
	collection := m.DB.Database("links").Collection(name)

	return collection
}

func (m *DB) Insert(ctx context.Context, collection *mongo.Collection, data *Link) error {
	data.ID = bson.NewObjectID()
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *DB) Update(ctx context.Context, collection *mongo.Collection, code *string, data *map[string]any) error {
	filter := bson.M{
		"short_link": code,
	}

	updateM := make(bson.M, len(*data))

	for key, val := range *data {
		updateM[key] = val
	}

	update := bson.D{{Key: "$set", Value: updateM}}

	_, err := collection.UpdateOne(ctx, filter, update)

	return err
}

func (m *DB) Delete(ctx context.Context, collection *mongo.Collection, code *string) error {
	_, err := collection.DeleteOne(ctx, bson.M{"short_link": code})
	return err
}

func (m *DB) GetByLink(ctx context.Context, collections *mongo.Collection, link *string) (*Link, error) {
	var result Link
	findOptions := bson.M{"link": *link}

	err := collections.FindOne(ctx, findOptions).Decode(&result)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (m *DB) GetByShortLink(ctx context.Context, collections *mongo.Collection, shortLink *string) (*Link, error) {
	var result Link
	findOptions := bson.M{"short_link": *shortLink}

	err := collections.FindOne(ctx, findOptions).Decode(&result)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (m *DB) GetAllByWhere(ctx context.Context, collections *mongo.Collection, filter *bson.M) ([]Link, error) {
	cursor, err := collections.Find(ctx, &filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var links []Link

	if err = cursor.All(context.TODO(), &links); err != nil {
		log.Fatal(err)
	}

	return links, nil
}
