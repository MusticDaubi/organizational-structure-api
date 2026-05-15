package repository

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
	Log *slog.Logger
}

func NewDB(dsn string, log *slog.Logger) (*DB, error) {
	gormLog := logger.New(
		slog.NewLogLogger(log.Handler(), slog.LevelError),
		logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   gormLog,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	log.Info("connected to database successfully")
	return &DB{DB: db, Log: log}, nil
}

func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return nil
	}
	db.Log.Info("closing database connection pool")
	return sqlDB.Close()
}

func BuildDSN(host, user, password, dbname, sslmode string, port int) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		host, port, user, password, dbname, sslmode,
	)
}

func (d *DB) InTransaction(ctx context.Context, f func(tx *gorm.DB) error) error {
	return d.DB.Transaction(func(tx *gorm.DB) error {
		return f(tx.WithContext(ctx))
	})
}
