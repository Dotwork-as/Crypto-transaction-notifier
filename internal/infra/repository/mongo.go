package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/you/wallet_transaction_notifier/internal/domain"
	"github.com/you/wallet_transaction_notifier/internal/ports"
)

// Mongo repositories with actual MongoDB implementation

var (
	mongoClient *mongo.Client
	mongoDB     *mongo.Database
)

func initMongoDB(uri string, dbName string) error {
	if mongoClient != nil {
		return nil // Already initialized
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return err
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return err
	}

	mongoClient = client
	mongoDB = client.Database(dbName)
	log.Printf("Connected to MongoDB: %s", dbName)
	return nil
}

type MongoWalletRepository struct{}

func NewMongoWalletRepository(uri string, dbName string) (ports.WalletRepository, error) {
	if err := initMongoDB(uri, dbName); err != nil {
		return nil, err
	}
	return &MongoWalletRepository{}, nil
}

func (r *MongoWalletRepository) Create(ctx context.Context, wallet domain.Wallet) error {
	if mongoDB == nil {
		return errors.New("MongoDB database not initialized")
	}

	// Ensure timestamps and ID.
	if wallet.CreatedAt.IsZero() {
		wallet.CreatedAt = time.Now()
	}
	// For simplicity we let Mongo assign _id if empty; it will be stored but
	// not strictly required for listing/deleting in this demo.

	collection := mongoDB.Collection("wallets")
	_, err := collection.InsertOne(ctx, wallet)
	return err
}

func (r *MongoWalletRepository) ListByUser(ctx context.Context, userID string) ([]domain.Wallet, error) {
	if mongoDB == nil {
		return nil, errors.New("MongoDB database not initialized")
	}

	collection := mongoDB.Collection("wallets")

	filter := bson.M{"userId": userID}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var wallets []domain.Wallet
	if err := cursor.All(ctx, &wallets); err != nil {
		return nil, err
	}
	return wallets, nil
}

func (r *MongoWalletRepository) Delete(ctx context.Context, userID string, walletID string) error {
	if mongoDB == nil {
		return errors.New("MongoDB database not initialized")
	}

	objectID, err := primitive.ObjectIDFromHex(walletID)
	if err != nil {
		return err
	}

	collection := mongoDB.Collection("wallets")

	filter := bson.M{
		"userId": userID,
		"_id":    objectID,
	}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("wallet not found")
	}

	return nil
}

// Sessions
type MongoSessionRepository struct{}

func NewMongoSessionRepository(uri string, dbName string) (ports.SessionRepository, error) {
	if err := initMongoDB(uri, dbName); err != nil {
		return nil, err
	}
	return &MongoSessionRepository{}, nil
}

func (r *MongoSessionRepository) UpsertTelegramSession(ctx context.Context, s domain.TelegramSession) error {
	collection := mongoDB.Collection("telegram_sessions")

	filter := bson.M{"chatId": s.ChatID}
	update := bson.M{
		"$set": bson.M{
			"chatId":     s.ChatID,
			"state":      s.State,
			"lastAction": s.LastAction,
			"updatedAt":  time.Now(),
		},
		"$setOnInsert": bson.M{
			"createdAt": time.Now(),
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := collection.UpdateOne(ctx, filter, update, opts)
	return err
}

func (r *MongoSessionRepository) GetTelegramSession(ctx context.Context, chatID string) (domain.TelegramSession, error) {
	collection := mongoDB.Collection("telegram_sessions")

	var session domain.TelegramSession
	filter := bson.M{"chatId": chatID}
	err := collection.FindOne(ctx, filter).Decode(&session)

	if err == mongo.ErrNoDocuments {
		// Return a new session if not found
		return domain.TelegramSession{
			ChatID:    chatID,
			State:     domain.StateIdle,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	}

	return session, err
}

// Subscriptions
type MongoSubscriptionRepository struct{}

func NewMongoSubscriptionRepository(uri string, dbName string) (ports.SubscriptionRepository, error) {
	if err := initMongoDB(uri, dbName); err != nil {
		return nil, err
	}
	return &MongoSubscriptionRepository{}, nil
}

func (r *MongoSubscriptionRepository) AddSubscription(ctx context.Context, sub domain.Subscription) error {
	collection := mongoDB.Collection("subscriptions")

	// Check if subscription already exists
	filter := bson.M{
		"chatId":     sub.ChatID,
		"blockchain": sub.Blockchain,
		"address":    sub.Address,
	}

	var existing domain.Subscription
	err := collection.FindOne(ctx, filter).Decode(&existing)
	if err == nil {
		// Subscription already exists
		return nil
	}

	if err != mongo.ErrNoDocuments {
		return err
	}

	// Insert new subscription
	_, err = collection.InsertOne(ctx, sub)
	return err
}

func (r *MongoSubscriptionRepository) RemoveSubscription(ctx context.Context, chatID string, blockchain string, address string) error {
	collection := mongoDB.Collection("subscriptions")

	filter := bson.M{
		"chatId":     chatID,
		"blockchain": blockchain,
		"address":    address,
	}

	_, err := collection.DeleteOne(ctx, filter)
	return err
}

func (r *MongoSubscriptionRepository) ListSubscriptions(ctx context.Context, chatID string, blockchain string) ([]domain.Subscription, error) {
	collection := mongoDB.Collection("subscriptions")

	filter := bson.M{
		"chatId":     chatID,
		"blockchain": blockchain,
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var subscriptions []domain.Subscription
	if err = cursor.All(ctx, &subscriptions); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (r *MongoSubscriptionRepository) ListSubscribersByAddress(ctx context.Context, blockchain string, address string) ([]domain.Subscription, error) {
	collection := mongoDB.Collection("subscriptions")

	filter := bson.M{
		"blockchain": blockchain,
		"address":    address,
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var subscriptions []domain.Subscription
	if err = cursor.All(ctx, &subscriptions); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (r *MongoSubscriptionRepository) GetUniqueAddresses(ctx context.Context, blockchain string) ([]string, error) {
	collection := mongoDB.Collection("subscriptions")

	filter := bson.M{
		"blockchain": blockchain,
	}

	// Use aggregation to get unique addresses
	pipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id": "$address",
		}},
		{"$project": bson.M{
			"address": "$_id",
			"_id":     0,
		}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		Address string `bson:"address"`
	}

	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	addresses := make([]string, len(results))
	for i, result := range results {
		addresses[i] = result.Address
	}

	return addresses, nil
}

// Notifications
type MongoNotificationRepository struct{}

func NewMongoNotificationRepository(uri string, dbName string) (ports.NotificationRepository, error) {
	if err := initMongoDB(uri, dbName); err != nil {
		return nil, err
	}
	return &MongoNotificationRepository{}, nil
}

func (r *MongoNotificationRepository) Save(ctx context.Context, n domain.Notification) error {
	if mongoDB == nil {
		log.Printf("❌ MongoDB database is nil - connection not initialized")
		return errors.New("MongoDB database not initialized")
	}

	collection := mongoDB.Collection("notifications")

	// Add timestamp if not set
	if n.Timestamp == 0 {
		n.Timestamp = time.Now().Unix()
	}

	_, err := collection.InsertOne(ctx, n)
	if err != nil {
		log.Printf("❌ MongoDB InsertOne failed: %v", err)
		return err
	}

	return nil
}

func (r *MongoNotificationRepository) ListByAddress(ctx context.Context, chatID string, blockchain string, address string, limit int) ([]domain.Notification, error) {
	collection := mongoDB.Collection("notifications")

	filter := bson.M{
		"chatId":     chatID,
		"blockchain": blockchain,
		"address":    address,
	}

	opts := options.Find()
	opts.SetSort(bson.M{"timestamp": -1}) // Sort by timestamp descending (newest first)
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notifications []domain.Notification
	if err = cursor.All(ctx, &notifications); err != nil {
		return nil, err
	}

	return notifications, nil
}
