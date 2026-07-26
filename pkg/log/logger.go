package log

import (
	"go.uber.org/zap"
)

func New(level string) *zap.Logger{
    var cfg zap.Config
    switch level{
        case "production":
            cfg = zap.NewProductionConfig()
        default:
            cfg = zap.NewDevelopmentConfig()
    }
    logger, err := cfg.Build()
    if err != nil{
        panic(err)
    }
    return logger
}