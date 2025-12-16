package configuration

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	client   string
	host     string
	name     string
	user     string
	password string
}

func (db *DBConfig) ConnectionString() string {
	return fmt.Sprintf("%s://%s:%s@%s/%s",
		db.client,
		db.user,
		db.password,
		db.host,
		db.name)
}

type Config struct {
	port string
	db   DBConfig
}

func (c *Config) Port() string { return c.port }
func (c *Config) DB() DBConfig { return c.db }

func Load() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		return nil, err
	}

	return &Config{
		port: os.Getenv("PORT"),
		db: DBConfig{
			client:   os.Getenv("DB_CLIENT"),
			host:     os.Getenv("DB_HOST"),
			name:     os.Getenv("DB_NAME"),
			user:     os.Getenv("DB_USER"),
			password: os.Getenv("DB_PASSWORD"),
		},
	}, nil
}
