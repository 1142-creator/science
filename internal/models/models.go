//知识库模型，后续可考虑升级为更复杂的结构

package models

import "time"

// 现有的模型保持不变...
type User struct {
    ID           uint      `json:"id"`
    Username     string    `json:"username"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"password_hash"`
    IsActive     bool      `json:"is_active"`
    IsAdmin      bool      `json:"is_admin"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type ChatSession struct {
    ID        uint      `json:"id"`
    UserID    uint      `json:"user_id"`
    Title     string    `json:"title"`
    Model     string    `json:"model"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type ChatMessage struct {
    ID        uint      `json:"id"`
    SessionID uint      `json:"session_id"`
    Role      string    `json:"role"`
    Content   string    `json:"content"`
    Tokens    int       `json:"tokens"`
    CreatedAt time.Time `json:"created_at"`
}

// ============ 新增：知识库相关模型 ============

// Document 文档模型
type Document struct {
    ID        uint      `json:"id"`
    UserID    uint      `json:"user_id"`
    Filename  string    `json:"filename"`
    Filepath  string    `json:"filepath,omitempty"` // 服务器存储路径（可选返回）
    Filetype  string    `json:"filetype"`           // text/plain, application/pdf 等
    Filesize  int64     `json:"filesize"`           // 文件大小（字节）
    Content   string    `json:"content,omitempty"`  // 文档内容（可选，搜索时返回）
    Status    string    `json:"status"`             // uploaded, processed, indexed, error
    ErrorMsg  string    `json:"error_msg,omitempty"` // 错误信息（如果有）
    CreatedAt time.Time `json:"created_at"`
}

// TextChunk 文本块模型（用于搜索优化）
type TextChunk struct {
    ID         uint      `json:"id"`
    DocumentID uint      `json:"document_id"`
    Content    string    `json:"content"`
    ChunkIndex int       `json:"chunk_index"`     // 块索引（0, 1, 2...）
    ChunkSize  int       `json:"chunk_size"`      // 块大小（字符数）
    Keywords   []string  `json:"keywords"`        // 关键词（用于快速搜索）
    CreatedAt  time.Time `json:"created_at"`
}

// SearchResult 搜索结果模型
type SearchResult struct {
    Document   *Document `json:"document"`
    Chunk      *TextChunk `json:"chunk,omitempty"`
    Relevance  float64   `json:"relevance"`  // 相关性分数（0-1）
    MatchCount int       `json:"match_count"` // 匹配关键词数量
    Snippet    string    `json:"snippet"`     // 匹配片段（预览）
}