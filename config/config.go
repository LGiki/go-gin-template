package config

import (
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
	"github.com/lgiki/go-gin-template/internal/env"
)

var (
	k            = koanf.New(".")
	configParser = toml.Parser()
)

type ServerConfig struct {
	ApiRunMode string `koanf:"ApiRunMode"`
	ApiPort    int    `koanf:"ApiPort"`
	// ApiReadTimeout in seconds
	ApiReadTimeout int `koanf:"ApiReadTimeout"`
	// ApiWriteTimeout in seconds
	ApiWriteTimeout int `koanf:"ApiWriteTimeout"`

	CorsAllowOrigins []string `koanf:"CorsAllowOrigins"`
	CorsAllowMethods []string `koanf:"CorsAllowMethods"`

	// JWT key files
	JwtPrivateKeyFilePath string `koanf:"JwtPrivateKeyFilePath"`
	JwtPublicKeyFilePath  string `koanf:"JwtPublicKeyFilePath"`
}

type AppConfig struct {
	DefaultPageSize int `koanf:"DefaultPageSize"`
	MaxPageSize     int `koanf:"MaxPageSize"`
}

type MainConfig struct {
	DatabaseDSN   string       `koanf:"DatabaseDSN"`
	TablePrefix   string       `koanf:"TablePrefix"`
	EnableSQLLog  bool         `koanf:"EnableSQLLog"`
	EnableLog     bool         `koanf:"EnableLog"`
	LogFileFolder string       `koanf:"LogFileFolder"`
	Server        ServerConfig `koanf:"Server"`
	App           AppConfig    `koanf:"App"`
}

func getConfigFilename(isDevMode bool) string {
	if isDevMode {
		return "dev.toml"
	} else {
		return "prod.toml"
	}
}

func getApiRunMode(isDevMode bool) string {
	if isDevMode {
		return gin.DebugMode
	} else {
		return gin.ReleaseMode
	}
}

func LoadAppConfig(configFolderPath string) (*MainConfig, error) {
	isDevMode := env.IsDevMode()
	configFilename := getConfigFilename(isDevMode)
	configFilePath := filepath.Join("config/", configFilename)
	apiRunMode := getApiRunMode(isDevMode)

	if err := k.Load(structs.Provider(MainConfig{
		EnableLog:     true,
		TablePrefix:   "stock.",
		LogFileFolder: "runtime/logs",
		EnableSQLLog:  true,
		Server: ServerConfig{
			ApiRunMode:      apiRunMode,
			ApiPort:         8080,
			ApiReadTimeout:  60,
			ApiWriteTimeout: 60,
			CorsAllowMethods: []string{
				"OPTIONS",
				"GET",
				"POST",
				"DELETE",
				"PUT",
			},
			JwtPrivateKeyFilePath: "keys/private.pem",
			JwtPublicKeyFilePath:  "keys/public.pem",
		},
		App: AppConfig{
			DefaultPageSize: 20,
			MaxPageSize:     100,
		},
	}, "koanf"), nil); err != nil {
		return nil, err
	}

	if err := k.Load(file.Provider(configFilePath), configParser); err != nil {
		return nil, err
	}

	var cfg MainConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
