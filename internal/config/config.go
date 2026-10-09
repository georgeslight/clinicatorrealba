package config

import "os"

type Config struct {
	BaseURL        string // public origin, e.g. https://clinicatorrealba.cl
	DatabasePath   string
	DentalinkToken string
	DentalinkMock  bool
}

// SMTP settings (SMTP_HOST/PORT/USER/PASS, CONTACT_FROM) are read by
// portal.NewSMTPMailer directly, same as totoeventos.
func FromEnv() Config {
	return Config{
		BaseURL:        getenv("BASE_URL", "http://localhost:3000"),
		DatabasePath:   getenv("DATABASE_PATH", "./data/portal.db"),
		DentalinkToken: os.Getenv("DENTALINK_TOKEN"),
		DentalinkMock:  os.Getenv("DENTALINK_MOCK") == "1",
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
