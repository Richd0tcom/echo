package config

import (

	"github.com/spf13/viper"
)

const (
	DBURL                = "DB_URL"
	JwtKey                = "JWT_KEY"
	JwtPublicKey          = "JWT_PUBLIC_KEY"
	OtpSecret             = "OTP_SECRET"
	Environment           = "ENVIRONMENT"
	SERVER_PORT           = "SERVER_PORT"
)


var appViper *viper.Viper

func GetViper() *viper.Viper {
	return appViper
}

func InitViper() {
	appViper = viper.GetViper()
	appViper.AutomaticEnv()
	appViper.SetDefault(Environment, "development")
}
