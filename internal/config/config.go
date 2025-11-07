package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Addr string `yaml:"address" env-required:"true"`
}

type Config struct {
	Env        string `yaml:"env" env:"ENV" env-required:"true"`
	DatabaseUrl string `yaml:"database_url" env:"DATABASE_URL" env-required:"true"`
	HTTPServer `yaml:"http_server"`
}

func LoadConfig() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath==""{
		flags:=flag.String("config","","configuartion file path")
		flag.Parse()
		configPath=*flags
		if configPath==""{
			log.Fatal("file path not found")
		}
	}
	if _,err:=os.Stat(configPath); os.IsNotExist(err){
		log.Fatalf("config file not found at %s",configPath)
	}
	var cfg Config
	configReadErr:=cleanenv.ReadConfig(configPath,&cfg)
	if configReadErr!=nil{
		log.Fatal("failed to read config file")
	}
	return &cfg
}