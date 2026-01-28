package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config all configuration for the application
type Config struct {
	// Server
	ServerAddress string `mapstructure:"SERVER_ADDRESS"`
	Environment   string `mapstructure:"ENV"`

	// Database Main
	DBServer          string `mapstructure:"DB_SERVER"`
	DBPort            int    `mapstructure:"DB_PORT"`
	DBName            string `mapstructure:"DB_NAME"`
	DBUser            string `mapstructure:"DB_USER"`
	DBPassword        string `mapstructure:"DB_PASSWORD"`
	DBMaxOpenConns    int    `mapstructure:"DB_MAX_OPEN_CONNS"`
	DBMaxIdleConns    int    `mapstructure:"DB_MAX_IDLE_CONNS"`
	DBConnMaxLifetime int    `mapstructure:"DB_CONN_MAX_LIFETIME"`

	// Database Log
	LogDBName string `mapstructure:"LOG_DB_NAME"`

	// Logging
	LogLevel  string `mapstructure:"LOG_LEVEL"`
	LogFormat string `mapstructure:"LOG_FORMAT"`

	// LDAP configuration
	LDAPServer   string `mapstructure:"LDAP_SERVER"`
	LDAPPort     int    `mapstructure:"LDAP_PORT"`
	LDAPBaseDN   string `mapstructure:"LDAP_BASE_DN"`
	LDAPUseSSL   bool   `mapstructure:"LDAP_USE_SSL"`
	LDAPIDFormat string `mapstructure:"LDAP_ID_FORMAT"`

	// JWT configuration
	JWTSecretKey     string        `mapstructure:"JWT_SECRET"`
	JWTRefreshKey    string        `mapstructure:"JWT_REFRESH"`
	JWTAccessExpiry  time.Duration `mapstructure:"JWT_ACCESS_EXPIRY"`
	JWTRefreshExpiry time.Duration `mapstructure:"JWT_REFRESH_EXPIRY"`
	Local            bool          `mapstructure:"LOCAL"`
}

// Load loads configuration from .env file and environment variables
func Load() (*Config, error) {
	// ตั้งค่าเริ่มต้น
	viper.SetDefault("SERVER_ADDRESS", ":8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
	viper.SetDefault("DB_MAX_IDLE_CONNS", 5)
	viper.SetDefault("DB_CONN_MAX_LIFETIME", 300) // 5 minutes
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")

	// โหลดไฟล์ .env (ถ้ามี)
	viper.SetConfigType("env")
	viper.SetConfigName(".env")
	viper.AddConfigPath(".")

	// อ่านไฟล์ .env แต่ไม่ล้มเหลวถ้าไม่พบ (สำหรับการใช้งานกับตัวแปรสภาพแวดล้อมล้วน)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// ล้มเหลวเฉพาะเมื่อพบ .env แต่อ่านไม่ได้
			return nil, fmt.Errorf("failed to read .env file: %w", err)
		}
		// ถ้าไม่พบไฟล์ .env จะใช้ตัวแปรสภาพแวดล้อมอย่างเดียว
		fmt.Println("Warning: .env file not found, using environment variables only")
	}

	// ให้ตัวแปรสภาพแวดล้อมมีความสำคัญเหนือกว่า
	viper.AutomaticEnv()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// ตรวจสอบค่าที่จำเป็น
	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// validateConfig ตรวจสอบว่าได้รับค่าที่จำเป็นทั้งหมด
func validateConfig(config *Config) error {
	if config.DBServer == "" {
		return fmt.Errorf("missing required environment variable: DB_SERVER")
	}
	if config.DBName == "" {
		return fmt.Errorf("missing required environment variable: DB_NAME")
	}
	if config.DBUser == "" {
		return fmt.Errorf("missing required environment variable: DB_USER")
	}
	if config.DBPassword == "" {
		return fmt.Errorf("missing required environment variable: DB_PASSWORD")
	}
	if config.LogDBName == "" {
		return fmt.Errorf("missing required environment variable: LOG_DB_NAME")
	}

	return nil
}
