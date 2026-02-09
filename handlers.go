package main

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

type Server struct {
    DB *gorm.DB
}

func (s *Server) AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
            return
        }
        parts := strings.SplitN(auth, " ", 2)
        token := parts[len(parts)-1]
        var user User
        if err := s.DB.Where("token = ?", token).First(&user).Error; err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            return
        }
        c.Set("user", user)
        c.Next()
    }
}

func (s *Server) CreateUser(c *gin.Context) {
    var payload struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    hashed, _ := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
    user := User{Username: payload.Username, Password: string(hashed)}
    if err := s.DB.Create(&user).Error; err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username})
}

func (s *Server) ListUsers(c *gin.Context) {
    var users []User
    s.DB.Find(&users)
    c.JSON(http.StatusOK, users)
}

func (s *Server) Login(c *gin.Context) {
    var payload struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    var user User
    if err := s.DB.Where("username = ?", payload.Username).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(payload.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    token := uuid.New().String()
    user.Token = token
    s.DB.Save(&user)
    c.JSON(http.StatusOK, gin.H{"token": token})
}

func (s *Server) CreateItem(c *gin.Context) {
    var item Item
    if err := c.ShouldBindJSON(&item); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    s.DB.Create(&item)
    c.JSON(http.StatusCreated, item)
}

func (s *Server) ListItems(c *gin.Context) {
    var items []Item
    s.DB.Find(&items)
    c.JSON(http.StatusOK, items)
}

func (s *Server) AddToCart(c *gin.Context) {
    var payload struct {
        ItemID uint `json:"item_id"`
    }
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    uI, _ := c.Get("user")
    user := uI.(User)

    // find or create cart for user
    var cart Cart
    err := s.DB.Where("user_id = ?", user.ID).First(&cart).Error
    if err != nil {
        cart = Cart{UserID: user.ID}
        s.DB.Create(&cart)
    }
    // add item
    ci := CartItem{CartID: cart.ID, ItemID: payload.ItemID}
    s.DB.Create(&ci)
    c.JSON(http.StatusCreated, ci)
}

func (s *Server) ListCarts(c *gin.Context) {
    var carts []Cart
    s.DB.Preload("Items.Item").Find(&carts)
    c.JSON(http.StatusOK, carts)
}

func (s *Server) CreateOrder(c *gin.Context) {
    var payload struct {
        CartID uint `json:"cart_id"`
    }
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    uI, _ := c.Get("user")
    user := uI.(User)

    var cart Cart
    if err := s.DB.Preload("Items").Where("id = ?", payload.CartID).First(&cart).Error; err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "cart not found"})
        return
    }
    if cart.UserID != user.ID {
        c.JSON(http.StatusForbidden, gin.H{"error": "cart does not belong to user"})
        return
    }
    order := Order{UserID: user.ID}
    s.DB.Create(&order)
    for _, ci := range cart.Items {
        oi := OrderItem{OrderID: order.ID, ItemID: ci.ItemID}
        s.DB.Create(&oi)
    }
    // clear cart items
    s.DB.Where("cart_id = ?", cart.ID).Delete(&CartItem{})
    c.JSON(http.StatusCreated, gin.H{"order_id": order.ID})
}

func (s *Server) ListOrders(c *gin.Context) {
    var orders []Order
    s.DB.Preload("Items.Item").Find(&orders)
    c.JSON(http.StatusOK, orders)
}
