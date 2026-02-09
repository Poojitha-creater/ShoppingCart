package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    db, err := gorm.Open(sqlite.Open("shopping.db"), &gorm.Config{})
    if err != nil {
        log.Fatal(err)
    }
    db.AutoMigrate(&User{}, &Item{}, &Cart{}, &CartItem{}, &Order{}, &OrderItem{})

    // seed some items if none exist
    var cnt int64
    db.Model(&Item{}).Count(&cnt)
    if cnt == 0 {
        items := []Item{{Name: "T-Shirt", Price: 19.99}, {Name: "Mug", Price: 9.99}, {Name: "Notebook", Price: 4.99}}
        for _, it := range items {
            db.Create(&it)
        }
    }

    srv := &Server{DB: db}
    r := gin.Default()

    r.POST("/users", srv.CreateUser)
    r.GET("/users", srv.ListUsers)
    r.POST("/users/login", srv.Login)

    r.POST("/items", srv.CreateItem)
    r.GET("/items", srv.ListItems)

    auth := r.Group("/")
    auth.Use(srv.AuthMiddleware())
    auth.POST("/carts", srv.AddToCart)
    auth.GET("/carts", srv.ListCarts)
    auth.POST("/orders", srv.CreateOrder)
    auth.GET("/orders", srv.ListOrders)

    log.Println("Starting server on :8080")
    r.Run(":8080")
}
