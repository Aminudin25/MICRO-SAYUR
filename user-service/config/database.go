package config

import (
	"fmt"
	"log"
	"user-service/database/seeds"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgres struct {
	DB *gorm.DB
}

func (cfg Config) ConnectionPostgres() (*Postgres, error) {
	dbConnString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.PsqlDB.User,
		cfg.PsqlDB.Password,
		cfg.PsqlDB.Host,
		cfg.PsqlDB.Port,
		cfg.PsqlDB.DBName,
	)

	db, err := gorm.Open(postgres.Open(dbConnString), &gorm.Config{})
	if err != nil {
		log.Printf("[ConnectionPostgres-1] failed to connect to postgres database %s: %v", cfg.PsqlDB.Host, err)
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("[ConnectionPostgres-2] failed to get database instance: %v", err)
		return nil, err
	}

	// seeds.SeedAdmin(db)
	seeds.SeedRole(db)

	sqlDB.SetMaxOpenConns(cfg.PsqlDB.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.PsqlDB.DBMaxIdleConns)

	return &Postgres{DB: db}, nil
}
