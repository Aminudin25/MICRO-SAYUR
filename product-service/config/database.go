package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// struct Postgres digunakan untuk menyimpan koneksi database postgres yang sudah terbuka. Kita menggunakan library gorm untuk mengelola koneksi database, sehingga kita bisa menggunakan fitur-fitur yang disediakan oleh gorm seperti auto migration, query builder, dll. Struct Postgres ini akan digunakan di dalam service untuk melakukan operasi CRUD pada database postgres.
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

	sqlDB.SetMaxOpenConns(cfg.PsqlDB.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.PsqlDB.DBMaxIdleConns)

	return &Postgres{DB: db}, nil
}
