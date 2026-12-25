package integration

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	testDB  *gorm.DB
	testRDB *redis.Client
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	// PostgreSQL + pgvector
	pgC, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("pgvector/pgvector:pg16"),
		postgres.WithDatabase("lms_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		log.Fatalf("pg container: %v", err)
	}
	defer pgC.Terminate(ctx)

	dsn, _ := pgC.ConnectionString(ctx, "sslmode=disable")
	testDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("gorm: %v", err)
	}
	_ = testDB.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error
	_ = testDB.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error

	// Redis
	rc, err := redis.RunContainer(ctx, testcontainers.WithImage("redis:7-alpine"))
	if err != nil {
		log.Fatalf("redis container: %v", err)
	}
	defer rc.Terminate(ctx)
	redisURL, _ := rc.ConnectionString(ctx)
	testRDB = redis.NewClient(&redis.Options{Addr: extractAddr(redisURL)})

	code := m.Run()
	os.Exit(code)
}

func extractAddr(url string) string {
	// redis://host:port → host:port
	return url[len("redis://"):]
}