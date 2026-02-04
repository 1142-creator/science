package storage

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "os"
    "sort"
    "strings"
    "sync"
    "time"
    
    "go-ai-backend/internal/models"
)

type Storage struct {
    Users      map[uint]*models.User       `json:"users"`
    Sessions   map[uint]*models.ChatSession `json:"sessions"`
    Messages   map[uint]*models.ChatMessage `json:"messages"`
    Documents  map[uint]*models.Document   `json:"documents"`
    TextChunks map[uint]*models.TextChunk  `json:"text_chunks"`
    
    NextUserID     uint `json:"next_user_id"`
    NextSessionID  uint `json:"next_session_id"`
    NextMessageID  uint `json:"next_message_id"`
    NextDocumentID uint `json:"next_document_id"`
    NextChunkID    uint `json:"next_chunk_id"`
    
    mu       sync.RWMutex
    filePath string
}

var instance *Storage
var once sync.Once

func GetStorage() *Storage {
    once.Do(func() {
        instance = &Storage{
            Users:      make(map[uint]*models.User),
            Sessions:   make(map[uint]*models.ChatSession),
            Messages:   make(map[uint]*models.ChatMessage),
            Documents:  make(map[uint]*models.Document),
            TextChunks: make(map[uint]*models.TextChunk),
            
            NextUserID:     1,
            NextSessionID:  1,
            NextMessageID:  1,
            NextDocumentID: 1,
            NextChunkID:    1,
            
            filePath: "./data/storage.json",
        }
        instance.loadFromFile()
    })
    return instance
}

// loadFromFile 从文件加载数据
func (s *Storage) loadFromFile() {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    // 创建数据目录
    if err := os.MkdirAll("./data", 0755); err != nil {
        log.Printf("⚠️ 创建数据目录失败: %v", err)
        return
    }
    
    // 检查文件是否存在
    if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
        log.Println("📁 存储文件不存在，创建新文件")
        return
    }
    
    // 读取文件
    data, err := ioutil.ReadFile(s.filePath)
    if err != nil {
        log.Printf("⚠️ 读取存储文件失败: %v", err)
        return
    }
    
    // 解析JSON
    if err := json.Unmarshal(data, s); err != nil {
        log.Printf("⚠️ 解析存储文件失败: %v", err)
        // 清空数据，避免使用损坏的数据
        s.Users = make(map[uint]*models.User)
        s.Sessions = make(map[uint]*models.ChatSession)
        s.Messages = make(map[uint]*models.ChatMessage)
        s.Documents = make(map[uint]*models.Document)
        s.TextChunks = make(map[uint]*models.TextChunk)
        return
    }
    
    log.Printf("✅ 从文件加载数据: %d 用户, %d 会话, %d 消息, %d 文档, %d 文本块", 
        len(s.Users), len(s.Sessions), len(s.Messages), len(s.Documents), len(s.TextChunks))
}

// saveToFile 保存数据到文件
func (s *Storage) saveToFile() {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    data, err := json.MarshalIndent(s, "", "  ")
    if err != nil {
        log.Printf("❌ 序列化数据失败: %v", err)
        return
    }
    
    if err := ioutil.WriteFile(s.filePath, data, 0644); err != nil {
        log.Printf("❌ 写入文件失败: %v", err)
        return
    }
    
    // log.Printf("💾 数据已保存到文件: %s", s.filePath)
}

// AutoSave 自动保存（定期）
func (s *Storage) AutoSave(interval time.Duration) {
    go func() {
        ticker := time.NewTicker(interval)
        defer ticker.Stop()
        
        for {
            <-ticker.C
            s.saveToFile()
        }
    }()
}

// ============ 用户操作方法 ============

// CreateUser 创建用户
func (s *Storage) CreateUser(user *models.User) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    // 检查用户名是否已存在
    for _, u := range s.Users {
        if u.Username == user.Username {
            return fmt.Errorf("用户名已存在")
        }
    }
    
    // 分配ID
    user.ID = s.NextUserID
    s.NextUserID++
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()
    
    // 保存到内存
    s.Users[user.ID] = user
    
    // 自动保存到文件
    go s.saveToFile()
    
    log.Printf("✅ 创建用户: %s (ID: %d)", user.Username, user.ID)
    return nil
}

// GetUserByUsername 通过用户名获取用户
func (s *Storage) GetUserByUsername(username string) (*models.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    for _, user := range s.Users {
        if user.Username == username {
            return user, nil
        }
    }
    
    return nil, fmt.Errorf("用户不存在")
}

// GetUserByID 通过ID获取用户
func (s *Storage) GetUserByID(id uint) (*models.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    user, exists := s.Users[id]
    if !exists {
        return nil, fmt.Errorf("用户不存在")
    }
    
    return user, nil
}

// ============ 会话操作方法 ============

// CreateSession 创建会话
func (s *Storage) CreateSession(session *models.ChatSession) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    session.ID = s.NextSessionID
    s.NextSessionID++
    session.CreatedAt = time.Now()
    session.UpdatedAt = time.Now()
    
    s.Sessions[session.ID] = session
    go s.saveToFile()
    
    log.Printf("✅ 创建会话: %s (ID: %d, 用户: %d)", session.Title, session.ID, session.UserID)
    return nil
}

// GetSessionsByUserID 获取用户的所有会话
func (s *Storage) GetSessionsByUserID(userID uint) ([]*models.ChatSession, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    var sessions []*models.ChatSession
    for _, session := range s.Sessions {
        if session.UserID == userID {
            sessions = append(sessions, session)
        }
    }
    
    // 按创建时间倒序排序
    sort.Slice(sessions, func(i, j int) bool {
        return sessions[i].CreatedAt.After(sessions[j].CreatedAt)
    })
    
    return sessions, nil
}

// GetSessionByID 通过ID获取会话
func (s *Storage) GetSessionByID(id uint) (*models.ChatSession, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    session, exists := s.Sessions[id]
    if !exists {
        return nil, fmt.Errorf("会话不存在")
    }
    
    return session, nil
}

// ============ 消息操作方法 ============

// CreateMessage 创建消息
func (s *Storage) CreateMessage(message *models.ChatMessage) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    message.ID = s.NextMessageID
    s.NextMessageID++
    message.CreatedAt = time.Now()
    
    s.Messages[message.ID] = message
    go s.saveToFile()
    
    return nil
}

// GetMessagesBySessionID 获取会话的所有消息
func (s *Storage) GetMessagesBySessionID(sessionID uint) ([]*models.ChatMessage, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    var messages []*models.ChatMessage
    for _, msg := range s.Messages {
        if msg.SessionID == sessionID {
            messages = append(messages, msg)
        }
    }
    
    // 按创建时间排序
    sort.Slice(messages, func(i, j int) bool {
        return messages[i].CreatedAt.Before(messages[j].CreatedAt)
    })
    
    return messages, nil
}

// ============ 文档操作方法 ============

// CreateDocument 创建文档
func (s *Storage) CreateDocument(doc *models.Document) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    doc.ID = s.NextDocumentID
    s.NextDocumentID++
    doc.CreatedAt = time.Now()
    
    // 确保状态正确
    if doc.Status == "" {
        doc.Status = "uploaded"
    }
    
    s.Documents[doc.ID] = doc
    go s.saveToFile()
    
    log.Printf("📄 创建文档: %s (ID: %d, 用户: %d, 大小: %d 字节)", 
        doc.Filename, doc.ID, doc.UserID, doc.Filesize)
    return nil
}

// GetDocumentByID 通过ID获取文档
func (s *Storage) GetDocumentByID(id uint) (*models.Document, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    doc, exists := s.Documents[id]
    if !exists {
        return nil, fmt.Errorf("文档不存在")
    }
    
    return doc, nil
}

// GetDocumentsByUserID 获取用户的所有文档
func (s *Storage) GetDocumentsByUserID(userID uint) ([]*models.Document, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    var docs []*models.Document
    for _, doc := range s.Documents {
        if doc.UserID == userID {
            docs = append(docs, doc)
        }
    }
    
    // 按创建时间倒序排序
    sort.Slice(docs, func(i, j int) bool {
        return docs[i].CreatedAt.After(docs[j].CreatedAt)
    })
    
    return docs, nil
}

// UpdateDocument 更新文档
func (s *Storage) UpdateDocument(doc *models.Document) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if _, exists := s.Documents[doc.ID]; !exists {
        return fmt.Errorf("文档不存在")
    }
    
    s.Documents[doc.ID] = doc
    go s.saveToFile()
    
    log.Printf("📝 更新文档: %s (ID: %d, 状态: %s)", 
        doc.Filename, doc.ID, doc.Status)
    return nil
}

// DeleteDocument 删除文档
func (s *Storage) DeleteDocument(id uint) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    doc, exists := s.Documents[id]
    if !exists {
        return fmt.Errorf("文档不存在")
    }
    
    // 删除文档相关的文本块
    for chunkID, chunk := range s.TextChunks {
        if chunk.DocumentID == id {
            delete(s.TextChunks, chunkID)
        }
    }
    
    delete(s.Documents, id)
    go s.saveToFile()
    
    log.Printf("🗑️ 删除文档: %s (ID: %d)", doc.Filename, id)
    return nil
}

// CreateTextChunk 创建文本块
func (s *Storage) CreateTextChunk(chunk *models.TextChunk) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    chunk.ID = s.NextChunkID
    s.NextChunkID++
    chunk.CreatedAt = time.Now()
    
    s.TextChunks[chunk.ID] = chunk
    return nil
}

// GetChunksByDocumentID 获取文档的所有文本块
func (s *Storage) GetChunksByDocumentID(docID uint) ([]*models.TextChunk, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    var chunks []*models.TextChunk
    for _, chunk := range s.TextChunks {
        if chunk.DocumentID == docID {
            chunks = append(chunks, chunk)
        }
    }
    
    // 按索引排序
    sort.Slice(chunks, func(i, j int) bool {
        return chunks[i].ChunkIndex < chunks[j].ChunkIndex
    })
    
    return chunks, nil
}

// SearchDocuments 搜索文档（简单字符串匹配）
func (s *Storage) SearchDocuments(query string, userID uint, limit int) ([]*models.SearchResult, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    if query == "" {
        return []*models.SearchResult{}, nil
    }
    
    query = strings.ToLower(strings.TrimSpace(query))
    queryWords := strings.Fields(query)
    
    var results []*models.SearchResult
    
    // 搜索文档内容
    for _, doc := range s.Documents {
        // 只搜索当前用户的文档
        if doc.UserID != userID {
            continue
        }
        
        // 跳过状态不是processed的文档
        if doc.Status != "processed" {
            continue
        }
        
        content := strings.ToLower(doc.Content)
        matchCount := 0
        
        // 计算匹配的关键词数量
        for _, word := range queryWords {
            if strings.Contains(content, word) {
                matchCount++
            }
        }
        
        // 如果有匹配
        if matchCount > 0 {
            // 计算相关性分数（简单版：匹配词数/总词数）
            totalWords := len(strings.Fields(content))
            _ = totalWords // 暂时不使用，避免编译警告
            
            relevance := float64(matchCount) / float64(len(queryWords))
            
            // 生成预览片段
            snippet := generateSnippet(doc.Content, queryWords, 150)
            
            result := &models.SearchResult{
                Document:   doc,
                Relevance:  relevance,
                MatchCount: matchCount,
                Snippet:    snippet,
            }
            
            results = append(results, result)
        }
    }
    
    // 按相关性排序
    sort.Slice(results, func(i, j int) bool {
        if results[i].Relevance != results[j].Relevance {
            return results[i].Relevance > results[j].Relevance
        }
        return results[i].MatchCount > results[j].MatchCount
    })
    
    // 限制返回数量
    if limit > 0 && len(results) > limit {
        results = results[:limit]
    }
    
    log.Printf("🔍 文档搜索: 查询 '%s', 用户 %d, 找到 %d 个结果", 
        query, userID, len(results))
    
    return results, nil
}

// ProcessDocument 处理文档（分块和提取关键词）
func (s *Storage) ProcessDocument(docID uint) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    doc, exists := s.Documents[docID]
    if !exists {
        return fmt.Errorf("文档不存在")
    }
    
    // 标记为处理中
    doc.Status = "processing"
    s.saveToFile()
    
    // 简单文本分块（按段落）
    paragraphs := strings.Split(doc.Content, "\n\n")
    chunkIndex := 0
    
    for _, para := range paragraphs {
        para = strings.TrimSpace(para)
        if para == "" {
            continue
        }
        
        // 如果段落太长，再按句子分割
        if len(para) > 1000 {
            sentences := strings.Split(para, "。")
            for _, sentence := range sentences {
                sentence = strings.TrimSpace(sentence)
                if sentence == "" {
                    continue
                }
                
                chunk := &models.TextChunk{
                    DocumentID: docID,
                    Content:    sentence + "。",
                    ChunkIndex: chunkIndex,
                    ChunkSize:  len(sentence),
                }
                
                s.NextChunkID++
                chunk.ID = s.NextChunkID
                chunk.CreatedAt = time.Now()
                s.TextChunks[chunk.ID] = chunk
                chunkIndex++
            }
        } else {
            chunk := &models.TextChunk{
                DocumentID: docID,
                Content:    para,
                ChunkIndex: chunkIndex,
                ChunkSize:  len(para),
            }
            
            s.NextChunkID++
            chunk.ID = s.NextChunkID
            chunk.CreatedAt = time.Now()
            s.TextChunks[chunk.ID] = chunk
            chunkIndex++
        }
    }
    
    // 标记为已处理
    doc.Status = "processed"
    s.saveToFile()
    
    log.Printf("🔄 处理文档完成: %s (ID: %d, 生成 %d 个文本块)", 
        doc.Filename, docID, chunkIndex)
    
    return nil
}

// ============ 辅助函数 ============

// generateSnippet 生成预览片段
func generateSnippet(content string, queryWords []string, maxLength int) string {
    content = strings.TrimSpace(content)
    
    // 如果内容很短，直接返回
    if len(content) <= maxLength {
        return content
    }
    
    // 寻找包含最多关键词的位置
    bestStart := 0
    maxMatches := 0
    
    contentLower := strings.ToLower(content)
    
    // 滑动窗口寻找最佳匹配位置
    for start := 0; start < len(content)-maxLength; start += 50 {
        end := start + maxLength
        if end > len(content) {
            end = len(content)
        }
        
        window := contentLower[start:end]
        matches := 0
        
        for _, word := range queryWords {
            if strings.Contains(window, word) {
                matches++
            }
        }
        
        if matches > maxMatches {
            maxMatches = matches
            bestStart = start
        }
    }
    
    // 生成片段
    snippet := content[bestStart:min(bestStart+maxLength, len(content))]
    
    // 添加省略号
    if bestStart > 0 {
        snippet = "..." + snippet
    }
    if bestStart+maxLength < len(content) {
        snippet = snippet + "..."
    }
    
    return snippet
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

// GetStats 获取统计信息
func (s *Storage) GetStats() map[string]interface{} {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    return map[string]interface{}{
        "users":         len(s.Users),
        "sessions":      len(s.Sessions),
        "messages":      len(s.Messages),
        "documents":     len(s.Documents),
        "text_chunks":   len(s.TextChunks),
        "next_user_id":     s.NextUserID,
        "next_session_id":  s.NextSessionID,
        "next_message_id":  s.NextMessageID,
        "next_document_id": s.NextDocumentID,
        "next_chunk_id":    s.NextChunkID,
    }
}