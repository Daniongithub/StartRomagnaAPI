package config

import (
	"os"
	"strconv"
	"strings"

	"startromagnaapi/internal/notify"

	"github.com/joho/godotenv"
)

var (
	START_GTFS_FTP string
	FTP_USERNAME   string
	FTP_PASSWORD   string

	OIDC_ISSUER_URL     string
	OIDC_CLIENT_ID      string
	OIDC_ALLOWED_GROUPS []string
	ENABLE_AUTH         bool

	DB_HOST     string
	DB_PORT     int
	DB_USERNAME string
	DB_PASSWORD string

	PORT string

	IS_PRIMARY bool

	ARRIVALS_LOAD_INTERVAL int
	ARRIVALS_DELAY_BUFFER  int
)

const (
	FEED_URL       = "https://www.startromagna.it/infobus/feed/"
	ROUTE_INFO_URL = "https://www.startromagna.it/orari-e-percorsi-vers-2-0/"
	CORSESOPP_URL  = "https://servizi.startromagna.it/corsesoppresse/CorseData.ashx"
)

func Load() {
	loadEnvironment()
	loadFTPAndDBSettings()
	IS_PRIMARY = getRequiredBool("IS_PRIMARY")

	// OAuth configuration.
	ENABLE_AUTH = getRequiredBool("ENABLE_AUTH")
	if ENABLE_AUTH {
		OIDC_ISSUER_URL = getRequired("OIDC_ISSUER_URL")
		OIDC_CLIENT_ID = getRequired("OIDC_CLIENT_ID")
		OIDC_ALLOWED_GROUPS = strings.Split(getRequired("OIDC_ALLOWED_GROUPS"), ",")
	}

	PORT = getRequired("PORT")

	ARRIVALS_LOAD_INTERVAL = getRequiredInt("ARRIVALS_LOAD_INTERVAL")
	ARRIVALS_DELAY_BUFFER = getRequiredInt("ARRIVALS_DELAY_BUFFER")
	if ARRIVALS_LOAD_INTERVAL <= 0 || ARRIVALS_DELAY_BUFFER < 0 {
		notify.Fatal("Invalid arrival intervals", nil)
	}
}

func LoadStaticImport() {
	loadEnvironment()
	IS_PRIMARY = getRequiredBool("IS_PRIMARY")
	if IS_PRIMARY {
		loadFTPAndDBSettings()
	}
}

func loadEnvironment() {
	envErr := godotenv.Load()
	telegram, telegramErr := loadTelegram(os.Getenv, os.Hostname)
	if telegramErr == nil {
		notify.ConfigureTelegram(telegram.BotToken, telegram.ChatIDs, telegram.HostName, telegram.StateDir)
	}
	if envErr != nil {
		// Dotenv parse errors can contain the contents of a configuration line.
		notify.Fatal("Failed to load the .env file", nil)
	}
	if telegramErr != nil {
		notify.Fatal(telegramErr.Error(), nil)
	}
}

func loadFTPAndDBSettings() {
	START_GTFS_FTP = getRequired("START_GTFS_FTP")
	FTP_USERNAME = getRequired("FTP_USERNAME")
	FTP_PASSWORD = getRequired("FTP_PASSWORD")

	DB_HOST = getRequired("DB_HOST")
	DB_PORT = getRequiredInt("DB_PORT")
	DB_USERNAME = getRequired("DB_USERNAME")
	DB_PASSWORD = getRequired("DB_PASSWORD")
	if DB_PORT < 1 || DB_PORT > 65535 {
		notify.Fatal("DB_PORT must be between 1 and 65535", nil)
	}
}

func getRequired(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(value) == "" {
		notify.Fatal("Missing required environment variable "+key, nil)
	}
	return value
}

func getRequiredBool(key string) bool {
	value, err := strconv.ParseBool(strings.TrimSpace(getRequired(key)))
	if err != nil {
		notify.Fatal("Invalid boolean value for "+key, nil)
	}
	return value
}

func getRequiredInt(key string) int {
	value, err := strconv.Atoi(getRequired(key))
	if err != nil {
		notify.Fatal("Invalid integer value for "+key, nil)
	}
	return value
}
