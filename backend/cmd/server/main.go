package main

import (
	"log"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/config"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/db"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/router"
)

func main() {
	cfg := config.Load()

	gdb, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("DB接続エラー: %v", err)
	}

	if err := db.Migrate(gdb, cfg); err != nil {
		log.Fatalf("マイグレーションエラー: %v", err)
	}

	r := router.New(gdb, cfg)

	log.Printf("サーバを起動します :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("サーバ起動エラー: %v", err)
	}
}
