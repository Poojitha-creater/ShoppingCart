package main

import (
    "gorm.io/gorm"
)

type User struct {
    gorm.Model
    Username string `gorm:"uniqueIndex" json:"username"`
    Password string `json:"-"`
    Token    string `gorm:"index" json:"token"`
}

type Item struct {
    gorm.Model
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

type Cart struct {
    gorm.Model
    UserID uint       `json:"user_id"`
    Items  []CartItem `json:"items"`
}

type CartItem struct {
    gorm.Model
    CartID uint `json:"cart_id"`
    ItemID uint `json:"item_id"`
    Item   Item `gorm:"foreignKey:ItemID" json:"item"`
}

type Order struct {
    gorm.Model
    UserID uint        `json:"user_id"`
    Items  []OrderItem `json:"items"`
}

type OrderItem struct {
    gorm.Model
    OrderID uint `json:"order_id"`
    ItemID  uint `json:"item_id"`
    Item    Item `gorm:"foreignKey:ItemID" json:"item"`
}
