package auction_test

import (
	"context"
	"fmt"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/infra/database/auction"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	mongoClient *mongo.Client
	database    *mongo.Database
)

func findProjectRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current working directory: %w", err)
	}

	currentDir := wd
	for {
		if _, err := os.Stat(filepath.Join(currentDir, "go.mod")); err == nil {
			return currentDir, nil
		}
		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir { // Reached file system root
			break
		}
		currentDir = parentDir
	}
	return "", fmt.Errorf("go.mod not found in current or parent directories")
}

func TestMain(m *testing.M) {
	err := setup()
	if err != nil {
		log.Fatalf("Failed to set up test environment: %v", err)
	}

	code := m.Run()

	err = teardown()
	if err != nil {
		log.Fatalf("Failed to tear down test environment: %v", err)
	}

	os.Exit(code)
}

func setup() error {
	log.Println("Setting up Docker container...")
	projectRoot, err := findProjectRoot()
	if err != nil {
		return err
	}

	cmd := exec.Command("docker-compose", "-f", filepath.Join(projectRoot, "docker-compose.yml"), "up", "-d", "mongodb_test")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to start docker-compose service mongodb_test: %w", err)
	}

	time.Sleep(5 * time.Second) // Give MongoDB some time to start

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI("mongodb://root:rootpassword@localhost:27018")
	mongoClient, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	err = mongoClient.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database = mongoClient.Database("testdb")

	log.Println("Docker container and MongoDB connected.")
	return nil
}

func teardown() error {
	log.Println("Tearing down Docker container...")
	if mongoClient != nil {
		err := mongoClient.Disconnect(context.Background())
		if err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}

	projectRoot, err := findProjectRoot()
	if err != nil {
		return err
	}
	cmd := exec.Command("docker-compose", "-f", filepath.Join(projectRoot, "docker-compose.yml"), "down", "-v", "mongodb_test")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to stop docker-compose service mongodb_test: %w", err)
	}
	log.Println("Docker container torn down.")
	return nil
}

func TestAuctionRepository_CreateAuction(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "1s")
	defer os.Unsetenv("AUCTION_INTERVAL")

	auctionRepository := auction.NewAuctionRepository(database)

	auctionEntity, err := auction_entity.CreateAuction(
		"test_product", "test_category", "test_description", auction_entity.New)
	assert.Nil(t, err)

	internalErr := auctionRepository.CreateAuction(context.Background(), auctionEntity)
	assert.Nil(t, internalErr)

	// Verify that the auction was inserted
	insertedAuction := &auction.AuctionEntityMongo{}
	filter := bson.M{"_id": auctionEntity.Id}
	findErr := database.Collection("auctions").FindOne(context.Background(), filter).Decode(insertedAuction)
	assert.Nil(t, findErr)
	assert.Equal(t, auction_entity.Active, insertedAuction.Status)

	// Wait for the goroutine to finish and trigger the update
	time.Sleep(2 * time.Second)

	// Verify that the auction status was updated to Completed
	updatedAuction := &auction.AuctionEntityMongo{}
	findErr = database.Collection("auctions").FindOne(context.Background(), filter).Decode(updatedAuction)
	assert.Nil(t, findErr)
	assert.Equal(t, auction_entity.Completed, updatedAuction.Status)
}