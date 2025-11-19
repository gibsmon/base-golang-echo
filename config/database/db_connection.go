package database

import (
	"ecom/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"sync"
	"time"
)

var (
	db   *gorm.DB
	once sync.Once
)

func Connection() *gorm.DB {
	once.Do(func() {
		dsn := "host=localhost user=postgres password=gibgib321 dbname=eco port=5432 sslmode=disable"
		var err error
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:                 logger.Default.LogMode(logger.Info),
			PrepareStmt:            true,
			SkipDefaultTransaction: true,
		})
		if err != nil {
			log.Fatal(err)
		}

		sqlDB, err := db.DB()
		if err != nil {
			log.Fatal(err)
		}

		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
		sqlDB.SetConnMaxIdleTime(10 * time.Minute)

		db.AutoMigrate(&entity.User{})
	})
	return db
}
