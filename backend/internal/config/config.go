package config

import "os"

// Config は環境変数から読み込むアプリ設定。
type Config struct {
	Port              string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	JWTSecret         string
	InitialAdminEmail string
	InitialAdminPass  string
}

func Load() Config {
	return Config{
		Port:              getEnv("PORT", "8080"),
		DBHost:            getEnv("DB_HOST", "mysql"),
		DBPort:            getEnv("DB_PORT", "3306"),
		DBUser:            getEnv("DB_USER", "tanacafe"),
		DBPassword:        getEnv("DB_PASSWORD", "tanacafe"),
		DBName:            getEnv("DB_NAME", "tanacafe"),
		JWTSecret:         getEnv("JWT_SECRET", "change-me-in-production"),
		InitialAdminEmail: getEnv("INITIAL_ADMIN_EMAIL", "r.ikura@msp-lab.org"),
		// パスワードは平文でハードコードせず、未設定ならdb.Migrateがランダム生成しログ出力する。
		InitialAdminPass: getEnv("INITIAL_ADMIN_PASSWORD", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
