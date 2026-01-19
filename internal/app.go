package internal

import "github.com/spf13/viper"

type Deps struct {
	// Logger        *config.Logger
	Viper         *viper.Viper
	
	// DBConn        *sqlx.DB
	// RedisClient   *redis.Client

	// Cache         *cache.Cache
}