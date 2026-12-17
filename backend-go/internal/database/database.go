package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"tameng-backend-go/internal/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	Redis *redis.Client
)

// InitDatabase opens the MySQL pool, applies idempotent schema migrations, and seeds required defaults.
func InitDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB from gorm: %w", err)
	}

	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL database: %w", err)
	}

	DB = db
	if applied, err := RunMigrations(DB); err != nil {
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	} else if applied > 0 {
		log.Printf("[DATABASE] Applied %d pending database migration(s).", applied)
	}

	if err := SeedDefaults(DB); err != nil {
		log.Printf("[DATABASE] Warning seeding defaults: %v", err)
	}

	log.Printf("[DATABASE] Successfully connected to MySQL at %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)
	return DB, nil
}

// InitRedis initializes the Redis client if reachable.
func InitRedis(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("[REDIS] Warning: Redis ping failed (%v). Running without Redis cache.", err)
		return nil, err
	}

	Redis = rdb
	log.Printf("[REDIS] Successfully connected to Redis at %s:%s", cfg.RedisHost, cfg.RedisPort)
	return Redis, nil
}
