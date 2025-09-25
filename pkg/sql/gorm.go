package sql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	"github.com/bonjertech/bonjer-go-kit/pkg/log"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	defaultDialect     = "mysql"
	defaultMaxIdle     = 5
	defaultMaxOpen     = 10
	defaultMaxLifetime = 30 * time.Minute
	queryTimeout       = 5 * time.Second
)

func ConnectDB(cfg *config.Env, log *log.Logger) (*gorm.DB, error) {
	if cfg == nil {
		return nil, errors.New("database configuration cannot be nil")
	}

	dialect := cfg.DbConnection
	if dialect == "" {
		dialect = defaultDialect
	}

	var (
		db  *gorm.DB
		err error
	)

	switch dialect {
	case "mysql":
		db, err = ConnectMysql(cfg, log)
	case "postgresql", "postgres":
		db, err = ConnectPostgresql(cfg, log)
	default:
		return nil, fmt.Errorf("unsupported database dialect: %s", dialect)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s database: %w", dialect, err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(defaultMaxIdle)
	sqlDB.SetMaxOpenConns(defaultMaxOpen)
	sqlDB.SetConnMaxLifetime(defaultMaxLifetime)

	return db, nil
}

// ConnectMysql establishes a MySQL database connection
func ConnectMysql(cfg *config.Env, log *log.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC&timeout=%s",
		cfg.DbUsername,
		cfg.DbPassword,
		cfg.DbHost,
		cfg.DbPort,
		cfg.DbDatabase,
		queryTimeout,
	)

	gormConfig := &gorm.Config{
		Logger: gormLogger(log, cfg.AppDebug),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	return gorm.Open(mysql.Open(dsn), gormConfig)
}

// ConnectPostgresql establishes a PostgreSQL database connection
func ConnectPostgresql(cfg *config.Env, log *log.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DbHost,
		cfg.DbUsername,
		cfg.DbPassword,
		cfg.DbDatabase,
		cfg.DbPort,
	)

	gormConfig := &gorm.Config{
		Logger: gormLogger(log, cfg.AppDebug),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	return gorm.Open(postgres.Open(dsn), gormConfig)
}

func gormLogger(log *log.Logger, debug bool) logger.Interface {
	logLevel := logger.Error
	if debug {
		logLevel = logger.Info
	}

	return logger.New(
		log.Logrus,
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logLevel,
			Colorful:                  true,
			IgnoreRecordNotFoundError: true,
		},
	)
}

// WithContext returns a database instance with context
func (pkg *Sql) WithContext(ctx context.Context) *gorm.DB {
	return pkg.GormDb.WithContext(ctx)
}

// Begin starts a new transaction
func (pkg *Sql) Begin() (*gorm.DB, error) {
	tx := pkg.GormDb.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return tx, nil
}

// Commit commits a transaction
func (pkg *Sql) Commit(tx *gorm.DB) error {
	if err := tx.Commit().Error; err != nil {
		pkg.log.Logrus.WithError(err).Error("failed to commit transaction")
		return err
	}
	return nil
}

// Rollback rolls back a transaction
func (pkg *Sql) Rollback(tx *gorm.DB) {
	if err := tx.Rollback().Error; err != nil {
		pkg.log.Logrus.WithError(err).Error("failed to rollback transaction")
	}
}

// Close closes the database connection
func (pkg *Sql) Close() error {
	if pkg.GormDb != nil {
		sqlDB, err := pkg.GormDb.DB()
		if err != nil {
			return fmt.Errorf("failed to get database instance: %w", err)
		}
		return sqlDB.Close()
	}
	return nil
}

// HealthCheck verifies the database connection
func (pkg *Sql) HealthCheck() error {
	if pkg.GormDb == nil {
		return errors.New("database connection is not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	sqlDB, err := pkg.GormDb.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	return sqlDB.PingContext(ctx)
}

// Migrate performs database migrations
func (pkg *Sql) Migrate(models ...interface{}) error {
	if err := pkg.GormDb.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	return nil
}

// Transaction executes a function within a transaction
func (pkg *Sql) Transaction(fn func(tx *gorm.DB) error) error {
	tx, err := pkg.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			pkg.Rollback(tx)
			panic(p) // re-throw panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		pkg.Rollback(tx)
		return err
	}

	return pkg.Commit(tx)
}
