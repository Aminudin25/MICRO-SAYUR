package config

// file ini digunakan untuk menyimpan konfigurasi aplikasi, seperti port, database, dll. Kita menggunakan library viper untuk membaca konfigurasi dari file .env atau environment variables.
// kenapa tidak menggunakan file config.yaml? karena kita ingin menyimpan konfigurasi dalam bentuk environment variables, sehingga lebih mudah untuk diubah tanpa harus mengubah kode program. Selain itu, menggunakan environment variables juga lebih aman karena tidak menyimpan informasi sensitif seperti password dalam file yang bisa diakses oleh orang lain.

import "github.com/spf13/viper"

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`

	JwtSecretKey string `json:"jwt_secret_key"`
}

type PsqlDB struct {
	Host           string `json:"host"`
	Port           string `json:"port"`
	User           string `json:"user"`
	Password       string `json:"password"`
	DBName         string `json:"db_name"`
	DBMaxOpenConns int    `json:"db_max_open_conns"`
	DBMaxIdleConns int    `json:"db_max_idle_conns"`
}

type RabbitMQ struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

type Supabase struct {
	Url    string `json:"url"`
	Key    string `json:"key"`
	Bucket string `json:"bucket"`
}

type Redis struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type Config struct {
	App      App      `json:"app"`
	PsqlDB   PsqlDB   `json:"psql_db"`
	RabbitMQ RabbitMQ `json:"rabbitmq"`
	Storage  Supabase `json:"storage"`
	Redis    Redis    `json:"redis"`
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort: viper.GetString("APP_PORT"),
			AppEnv:  viper.GetString("APP_ENV"),

			JwtSecretKey: viper.GetString("JWT_SECRET_KEY"),
		},
		PsqlDB: PsqlDB{
			Host:           viper.GetString("DATABASE_HOST"),
			Port:           viper.GetString("DATABASE_PORT"),
			User:           viper.GetString("DATABASE_USER"),
			Password:       viper.GetString("DATABASE_PASSWORD"),
			DBName:         viper.GetString("DATABASE_NAME"),
			DBMaxOpenConns: viper.GetInt("DATABASE_MAX_OPEN_CONNECTIONS"),
			DBMaxIdleConns: viper.GetInt("DATABASE_MAX_IDLE_CONNECTIONS"),
		},
		RabbitMQ: RabbitMQ{
			Host:     viper.GetString("RABBITMQ_HOST"),
			Port:     viper.GetString("RABBITMQ_PORT"),
			User:     viper.GetString("RABBITMQ_USER"),
			Password: viper.GetString("RABBITMQ_PASSWORD"),
		},
		Storage: Supabase{
			Url:    viper.GetString("SUPABASE_STORAGE_URL"),
			Key:    viper.GetString("SUPABASE_STORAGE_KEY"),
			Bucket: viper.GetString("SUPABASE_STORAGE_BUCKET"),
		},
		Redis: Redis{
			Host: viper.GetString("REDIS_HOST"),
			Port: viper.GetString("REDIS_PORT"),
		},
	}
}
