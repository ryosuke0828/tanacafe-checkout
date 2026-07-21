package db

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/config"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/models"
)

func generateRandomPassword() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Connect はMySQLへの接続をリトライしながら確立し、コネクションプールの上限を
// 設定する（サーバ本来の用途を圧迫しないよう、コネクション数とアイドル時間を制限する）。
func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	var gdb *gorm.DB
	var err error
	for i := 0; i < 30; i++ {
		gdb, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormlogger.Warn),
		})
		if err == nil {
			break
		}
		log.Printf("MySQLへの接続待機中... (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("MySQLへの接続に失敗しました: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	// 小規模ラボサーバ運用のため、コネクション数を抑えメモリ・リソース消費を制限する。
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return gdb, nil
}

// Migrate はテーブルを作成し、初期adminユーザが存在しない場合は作成する。
func Migrate(gdb *gorm.DB, cfg config.Config) error {
	if err := gdb.AutoMigrate(&models.User{}, &models.Product{}, &models.Purchase{}, &models.Setting{}); err != nil {
		return err
	}

	var count int64
	if err := gdb.Model(&models.User{}).Where("email = ?", cfg.InitialAdminEmail).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		password := cfg.InitialAdminPass
		if password == "" {
			generated, err := generateRandomPassword()
			if err != nil {
				return err
			}
			password = generated
			log.Printf("INITIAL_ADMIN_PASSWORD が未設定のため、初期adminパスワードをランダム生成しました。ログイン後は必ずパスワードを変更してください。")
			log.Printf("初期adminパスワード（この起動ログでのみ表示されます）: %s", password)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		admin := models.User{
			Email:        cfg.InitialAdminEmail,
			PasswordHash: string(hash),
			DisplayName:  "管理者",
			IsAdmin:      true,
		}
		if err := gdb.Create(&admin).Error; err != nil {
			return err
		}
		log.Printf("初期adminユーザを作成しました: %s", cfg.InitialAdminEmail)
	}

	var settingCount int64
	if err := gdb.Model(&models.Setting{}).Where("`key` = ?", models.SettingKeyPayPayLink).Count(&settingCount).Error; err != nil {
		return err
	}
	if settingCount == 0 {
		if err := gdb.Create(&models.Setting{Key: models.SettingKeyPayPayLink, Value: ""}).Error; err != nil {
			return err
		}
	}

	return nil
}
