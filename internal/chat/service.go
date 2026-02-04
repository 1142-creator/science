package chat

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "strings"
    "time"
    
    "go-ai-backend/internal/config"
    "go-ai-backend/internal/models/db"
    "go-ai-backend/pkg/database"
    
    openai "github.com/sashabaranov/go-openai"
)

type ChatService struct {
    openaiClient *openai.Client
}

func NewChatService() *ChatService {
    cfg := config.AppConfig
    
    clientConfig := openai.DefaultConfig(cfg.DeepSeekAPIKey)
    clientConfig.BaseURL = cfg.DeepSeekBaseURL
    
    return &ChatService{
        openaiClient: openai.NewClientWithConfig(clientConfig),
    }
}

// CreateSession 创建聊天会话
func (s *ChatService) CreateSession(userID uint, title string) (*db.ChatSession, error) {
    if title == "" {
        title = "新对话"
    }
    
    session := &db.ChatSession{
        UserID: userID,
        Title:  title,
        Model:  config.AppConfig.DeepSeekModel,
    }
    
    result := database.DB.Create(session)
    if result.Error != nil {
        return nil, result.Error
    }
    
    return session, nil
}

// GetSessions 获取用户的所有会话
func (s *ChatService) GetSessions(userID uint) ([]db.ChatSession, error) {
    var sessions []db.ChatSession
    result := database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&sessions)
    return sessions, result.Error
}

// GetMessages 获取会话的消息
func (s *ChatService) GetMessages(sessionID uint, userID uint) ([]db.ChatMessage, error) {
    var messages []db.ChatMessage
    result := database.DB.Where("session_id = ?", sessionID).
        Joins("JOIN chat_sessions ON chat_sessions.id = chat_messages.session_id").
        Where("chat_sessions.user_id = ?", userID).
        Order("chat_messages.created_at ASC").
        Find(&messages)
    return messages, result.Error
}

// SendMessage 发送消息并获取回复（非流式版本，先做简化）
func (s *ChatService) SendMessage(sessionID uint, userID uint, content string) (*db.ChatMessage, error) {
    // 1. 保存用户消息
    userMessage := &db.ChatMessage{
        SessionID: sessionID,
        Role:      "user",
        Content:   content,
    }
    
    if err := database.DB.Create(userMessage).Error; err != nil {
        return nil, err
    }
    
    // 2. 获取历史消息
    messages, err := s.GetMessages(sessionID, userID)
    if err != nil {
        return nil, err
    }
    
    // 3. 构建OpenAI消息格式
    openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
    for i, msg := range messages {
        openaiMessages[i] = openai.ChatCompletionMessage{
            Role:    msg.Role,
            Content: msg.Content,
        }
    }
    
    // 4. 调用DeepSeek API
    resp, err := s.openaiClient.CreateChatCompletion(
        context.Background(),
        openai.ChatCompletionRequest{
            Model:    config.AppConfig.DeepSeekModel,
            Messages: openaiMessages,
        },
    )
    
    if err != nil {
        log.Printf("❌ DeepSeek API调用失败: %v", err)
        return nil, fmt.Errorf("AI服务暂时不可用: %v", err)
    }
    
    // 5. 保存AI回复
    aiMessage := &db.ChatMessage{
        SessionID: sessionID,
        Role:      "assistant",
        Content:   resp.Choices[0].Message.Content,
        Tokens:    resp.Usage.TotalTokens,
    }
    
    if err := database.DB.Create(aiMessage).Error; err != nil {
        return nil, err
    }
    
    // 6. 更新会话标题（如果是第一条消息）
    if len(messages) == 1 { // 只有刚创建的user消息
        title := generateTitle(content)
        database.DB.Model(&db.ChatSession{}).Where("id = ?", sessionID).Update("title", title)
    }
    
    return aiMessage, nil
}

// 生成会话标题
func generateTitle(content string) string {
    if len(content) > 30 {
        return content[:30] + "..."
    }
    return content
}