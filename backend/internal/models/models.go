package models

import "time"

// User はログイン可能な永続ユーザー（ゲストは含まない）を表す。
type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	DisplayName  string    `gorm:"size:255;not null" json:"display_name"`
	IsAdmin      bool      `gorm:"not null;default:false" json:"is_admin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Product はバーコードで引き当てる商品マスタ。
type Product struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Barcode   string    `gorm:"uniqueIndex;size:64;not null" json:"barcode"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Price     int       `gorm:"not null" json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Purchase は購入（決済）履歴。ゲストの場合 UserID は nil、IsGuest=true となる。
type Purchase struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	UserID      *uint64   `gorm:"index" json:"user_id"`
	User        *User     `json:"user,omitempty"`
	IsGuest     bool      `gorm:"not null;default:false" json:"is_guest"`
	ProductID   uint64    `gorm:"not null" json:"product_id"`
	ProductName string    `gorm:"size:255;not null" json:"product_name"`
	Amount      int       `gorm:"not null" json:"amount"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
}

// Setting はアプリ全体の設定値（PayPay送金リンクなど）を保持するKVS。
type Setting struct {
	Key   string `gorm:"primaryKey;size:64" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

const SettingKeyPayPayLink = "paypay_link"
