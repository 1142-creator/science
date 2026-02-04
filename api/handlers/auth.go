//暂未使用，如需将密码系统升级为哈希可考虑利用此文件

package handlers

import (
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
    "go-ai-backend/internal/auth"
    "go-ai-backend/internal/config"
    "go-ai-backend/internal/models/db"
    "go-ai-backend/pkg/database"
)

type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=3,max=50"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

// Register 用户注册
func Register(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误", "details": err.Error()})
        return
    }
    
    // 检查用户名是否已存在
    var existingUser db.User
    if err := database.DB.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "用户名或邮箱已存在"})
        return
    }
    
    // 哈希密码
    hashedPassword, err := auth.HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "系统错误"})
        return
    }
    
    // 创建用户
    user := db.User{
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: hashedPassword,
        IsActive:     true,
        IsAdmin:      false,
    }
    
    if err := database.DB.Create(&user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "message": "注册成功",
        "user": gin.H{
            "id":       user.ID,
            "username": user.Username,
            "email":    user.Email,
        },
    })
}

// Login 用户登录
func Login(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
        return
    }
    
    // 查找用户
    var user db.User
    if err := database.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
        return
    }
    
    // 验证密码
    if !auth.CheckPassword(req.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
        return
    }
    
    // 检查用户状态
    if !user.IsActive {
        c.JSON(http.StatusForbidden, gin.H{"error": "账户已被禁用"})
        return
    }
    
    // 生成JWT令牌
    token, err := auth.GenerateToken(user.ID, user.Username, user.IsAdmin, config.AppConfig.JWTSecret, config.AppConfig.JWTExpireHours)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "message": "登录成功",
        "token":   token,
        "user": gin.H{
            "id":       user.ID,
            "username": user.Username,
            "email":    user.Email,
            "is_admin": user.IsAdmin,
        },
        "expires_in": config.AppConfig.JWTExpireHours * 3600,
    })
}