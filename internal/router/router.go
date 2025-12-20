package router

import (
	"github.com/spf13/viper"
	"project/internal/handler"
	"project/pkg/jwt"
	"project/pkg/log"
)

type RouterDeps struct {
	Logger      *log.Logger
	Config      *viper.Viper
	JWT         *jwt.JWT
	UserHandler handler.UserHandler
}
