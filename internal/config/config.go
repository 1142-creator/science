//暂未使用，配置管理模块，目前此功能已经在main.go中实现，不过建议保留此文件

package config

import (
    "github.com/joho/godotenv"
    "log"
    "os"
    "strconv"
)

type Config struct {
    ServerPort      string
    DatabaseURL     string
    JWTSecret       string
    JWTExpireHours  int
    DeepSeekAPIKey  string
    DeepSeekBaseURL string
    DeepSeekModel   string
    UploadDir       string
    ModelPath       string
}

var AppConfig *Config

func InitConfig() error {
    // 加载.env文件
    if err := godotenv.Load(); err != nil {
        log.Println("⚠️ .env文件未找到，使用环境变量")
    }

    jwtExpireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))

    AppConfig = &Config{
        ServerPort:      getEnv("SERVER_PORT", "8080"),
        DatabaseURL:     getEnv("DATABASE_URL", "./data/scisense.db"),
        JWTSecret:       getEnv("JWT_SECRET", "default-secret-key"),
        JWTExpireHours:  jwtExpireHours,
        DeepSeekAPIKey:  getEnv("DEEPSEEK_API_KEY", ""),
        DeepSeekBaseURL: getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
        DeepSeekModel:   getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
        UploadDir:       getEnv("UPLOAD_DIR", "./uploads"),
        ModelPath:       getEnv("MODEL_PATH", "./models/yolov8n.onnx"),
    }

    // 创建必要目录
    os.MkdirAll("./data", 0755)
    os.MkdirAll(AppConfig.UploadDir, 0755)
    os.MkdirAll("./models", 0755)

    return nil
}

func getEnv(key, defaultValue string) string {
    value := os.Getenv(key)
    if value == "" {
        return defaultValue
    }
    return value
}