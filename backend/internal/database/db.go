package database

import (
	"context"
	"fmt"
	"time"

	cfg "go-boilerplate/internal/config"
	zaplog "go-boilerplate/internal/logger"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlog "gorm.io/gorm/logger"
)

var DB *gorm.DB

// ZapGormLogger is a custom GORM logger wrapper that uses Zap logger.
type ZapGormLogger struct {
	ZapLogger     *zap.Logger
	SlowThreshold time.Duration
}

func (l *ZapGormLogger) LogMode(level gormlog.LogLevel) gormlog.Interface {
	return l
}

func (l *ZapGormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.ZapLogger.Info(fmt.Sprintf(msg, data...))
}

func (l *ZapGormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.ZapLogger.Warn(fmt.Sprintf(msg, data...))
}

func (l *ZapGormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.ZapLogger.Error(fmt.Sprintf(msg, data...))
}

func (l *ZapGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []zap.Field{
		zap.Duration("elapsed", elapsed),
		zap.Int64("rows", rows),
		zap.String("sql", sql),
	}

	if err != nil && err != gorm.ErrRecordNotFound {
		l.ZapLogger.Error("GORM Trace Error", append(fields, zap.Error(err))...)
		return
	}

	if l.SlowThreshold > 0 && elapsed > l.SlowThreshold {
		l.ZapLogger.Warn("GORM Slow Query Detect", fields...)
		return
	}

	l.ZapLogger.Debug("GORM SQL Execution", fields...)
}

// ConnectDB establishes connection to PostgreSQL database
func ConnectDB(c *cfg.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
		c.Database.Timezone,
	)

	gormLogger := &ZapGormLogger{
		ZapLogger:     zaplog.Log,
		SlowThreshold: 200 * time.Millisecond,
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Set connection pool limits
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
	return db, nil
}
