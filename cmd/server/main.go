//主函数，服务器初始化和路由设置等基本功能均在此实现，目前文件较大，后续功能建议只增添不删改，如有需要建议谨慎修改且保留当版本，其他文件同
//下面的storage.json是文件存储结构，如有需要可以升级为SQ.List，但务必保留当前版本以保证数据兼容性，其他文件同
//当前拥有的文件结构、文件名除特殊情况外请勿修改，更不要删除
//yolov8.onnx模型文件是占位文件，先勿删除，如有升级真正的yolov8模型替换即可
//标注test的都是测试用的，可以删除，也可以留作后续测试使用
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "io/ioutil"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "time"
    
    "go-ai-backend/internal/ai"
    "go-ai-backend/internal/models"
    "go-ai-backend/internal/storage"
)

func main() {
    // 初始化文件存储
    storage := storage.GetStorage()
    storage.AutoSave(30 * time.Second) // 每30秒自动保存一次
    
    log.Println("📁 文件存储已初始化")
    
    // 初始化测试用户（如果不存在）
    initTestUser(storage)
    
    // 创建上传目录
    createUploadDir()
    
    // ✅ 新增：创建知识库文件目录
    createKBDir()

    // 设置路由（保持不变）
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/upload", uploadHandler)
    
    // 新的API路由
    http.HandleFunc("/api/auth/register", registerHandler)
    http.HandleFunc("/api/auth/login", loginHandler)
    http.HandleFunc("/api/chat/sessions", chatSessionsHandler)
    http.HandleFunc("/api/chat/messages", chatMessagesHandler)
    http.HandleFunc("/api/chat/stream", streamChatHandler)

        // ✅ 新增：知识库API路由
    http.HandleFunc("/api/kb/documents", kbDocumentsHandler)       // 文档列表/上传
    http.HandleFunc("/api/kb/documents/", kbDocumentHandler)       // 单个文档操作
    http.HandleFunc("/api/kb/search", kbSearchHandler)             // 文档搜索
    http.HandleFunc("/api/kb/process", kbProcessHandler)           // 文档处理
    
    // 静态文件
    http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
    http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
    
    port := ":8080"
    fmt.Printf("🚀 Scisense服务器启动中...\n")
    fmt.Printf("📡 访问地址: http://localhost%s\n", port)
    fmt.Printf("💾 数据文件: ./data/storage.json\n")
    fmt.Printf("🔐 注册接口: POST http://localhost%s/api/auth/register\n", port)
    fmt.Printf("🔐 登录接口: POST http://localhost%s/api/auth/login\n", port)
    fmt.Printf("💬 普通聊天: POST http://localhost%s/api/chat/messages\n", port)
    fmt.Printf("⚡ 流式聊天: POST http://localhost%s/api/chat/stream\n", port)
    fmt.Printf("📸 图片上传: http://localhost%s/upload\n", port)
    fmt.Printf("🧪 测试页面: http://localhost%s/static/test-chat.html\n", port)
    
    if err := http.ListenAndServe(port, nil); err != nil {
        log.Fatal("❌ 服务器启动失败: ", err)
    }
}

// 初始化测试用户
func initTestUser(storage *storage.Storage) {
    // 检查测试用户是否已存在
    _, err := storage.GetUserByUsername("test")
    if err != nil {
        // 创建测试用户
        testUser := &models.User{
            Username:     "test",
            Email:        "test@example.com",
            PasswordHash: "test123", // 简化，实际应哈希
            IsActive:     true,
            IsAdmin:      false,
        }
        
        if err := storage.CreateUser(testUser); err != nil {
            log.Printf("⚠️ 创建测试用户失败: %v", err)
        } else {
            log.Printf("✅ 创建测试用户: %s (ID: %d)", testUser.Username, testUser.ID)
        }
    } else {
        log.Println("✅ 测试用户已存在")
    }
}

// ============ 原有的处理函数 ============

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    storage := storage.GetStorage()
    stats := storage.GetStats()
    
    fmt.Fprintf(w, `{
        "message": "Scisense AI 后端服务",
        "status": "running",
        "version": "1.0.0",
        "features": [
            "用户认证",
            "AI对话", 
            "流式输出",
            "图片分析",
            "知识库系统"
        ],
        "statistics": {
            "users": %d,
            "sessions": %d,
            "messages": %d,
            "documents": %d,
            "text_chunks": %d
        },
        "endpoints": {
            "health": "/health",
            "register": "/api/auth/register",
            "login": "/api/auth/login",
            "chat": "/api/chat/messages",
            "chat_stream": "/api/chat/stream",
            "upload": "/upload",
            "kb_documents": "/api/kb/documents",
            "kb_search": "/api/kb/search"
        }
    }`, 
    stats["users"], stats["sessions"], stats["messages"], 
    stats["documents"], stats["text_chunks"])
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprintf(w, `{"status": "healthy", "time": "%s"}`, time.Now().Format(time.RFC3339))
}

// 创建知识库文件目录
func createKBDir() {
    kbDir := "./kb-files"
    if _, err := os.Stat(kbDir); os.IsNotExist(err) {
        err := os.MkdirAll(kbDir, 0755)
        if err != nil {
            log.Printf("⚠️ 创建知识库目录失败: %v", err)
        } else {
            log.Printf("✅ 创建知识库目录: %s", kbDir)
        }
    }
}

func createUploadDir() {
    uploadDir := "./uploads"
    if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
        err := os.Mkdir(uploadDir, 0755)
        if err != nil {
            log.Printf("⚠️ 创建上传目录失败: %v", err)
        } else {
            log.Printf("✅ 创建上传目录: %s", uploadDir)
        }
    }
}

// ============ 新的认证处理函数 ============

func registerHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    if r.Method != "POST" {
        http.Error(w, `{"error": "只支持POST方法"}`, http.StatusMethodNotAllowed)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    
    var req struct {
        Username string `json:"username"`
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
        return
    }
    
    // 使用文件存储
    storage := storage.GetStorage()
    
    // 检查用户名是否已存在
    _, err := storage.GetUserByUsername(req.Username)
    if err == nil {
        http.Error(w, `{"error": "用户名已存在"}`, http.StatusConflict)
        return
    }
    
    // 创建用户
    user := &models.User{
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: req.Password, // 简化，实际应哈希
        IsActive:     true,
        IsAdmin:      false,
    }
    
    if err := storage.CreateUser(user); err != nil {
        http.Error(w, `{"error": "创建用户失败"}`, http.StatusInternalServerError)
        return
    }
    
    response := map[string]interface{}{
        "message": "注册成功",
        "user": map[string]interface{}{
            "id":       user.ID,
            "username": user.Username,
            "email":    user.Email,
        },
    }
    
    json.NewEncoder(w).Encode(response)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    if r.Method != "POST" {
        http.Error(w, `{"error": "只支持POST方法"}`, http.StatusMethodNotAllowed)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
        return
    }
    
    // 使用文件存储
    storage := storage.GetStorage()
    
    // 查找用户
    user, err := storage.GetUserByUsername(req.Username)
    if err != nil {
        http.Error(w, `{"error": "用户名或密码错误"}`, http.StatusUnauthorized)
        return
    }
    
    // 验证密码（简化版）
    if user.PasswordHash != req.Password {
        http.Error(w, `{"error": "用户名或密码错误"}`, http.StatusUnauthorized)
        return
    }
    
    if !user.IsActive {
        http.Error(w, `{"error": "账户已被禁用"}`, http.StatusForbidden)
        return
    }
    
    // 生成简化token
    response := map[string]interface{}{
        "message": "登录成功",
        "token":   fmt.Sprintf("user-%d", user.ID),
        "user": map[string]interface{}{
            "id":       user.ID,
            "username": user.Username,
            "email":    user.Email,
            "is_admin": user.IsAdmin,
        },
    }
    
    json.NewEncoder(w).Encode(response)
}

// ============ 聊天处理函数 ============

func chatSessionsHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    w.Header().Set("Content-Type", "application/json")
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    storage := storage.GetStorage()
    
    if r.Method == "POST" {
        // 创建新会话
        var req struct {
            Title string `json:"title"`
        }
        
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
            return
        }
        
        if req.Title == "" {
            req.Title = "新对话"
        }
        
        session := &models.ChatSession{
            UserID: userID,
            Title:  req.Title,
            Model:  "scisense-ai",
        }
        
        if err := storage.CreateSession(session); err != nil {
            http.Error(w, `{"error": "创建会话失败"}`, http.StatusInternalServerError)
            return
        }
        
        json.NewEncoder(w).Encode(session)
        return
    }
    
    if r.Method == "GET" {
        // 获取用户的所有会话
        sessions, err := storage.GetSessionsByUserID(userID)
        if err != nil {
            http.Error(w, `{"error": "获取会话失败"}`, http.StatusInternalServerError)
            return
        }
        
        json.NewEncoder(w).Encode(sessions)
        return
    }
    
    http.Error(w, `{"error": "不支持的请求方法"}`, http.StatusMethodNotAllowed)
}

func chatMessagesHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    w.Header().Set("Content-Type", "application/json")
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    storage := storage.GetStorage()
    
    if r.Method == "POST" {
        var req struct {
            SessionID uint   `json:"session_id"`
            Content   string `json:"content"`
        }
        
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
            return
        }
        
        // 检查会话是否属于该用户
        session, err := storage.GetSessionByID(req.SessionID)
        if err != nil || session.UserID != userID {
            http.Error(w, `{"error": "会话不存在或无权访问"}`, http.StatusForbidden)
            return
        }
        
        // 保存用户消息
        userMsg := &models.ChatMessage{
            SessionID: req.SessionID,
            Role:      "user",
            Content:   req.Content,
        }
        
        if err := storage.CreateMessage(userMsg); err != nil {
            http.Error(w, `{"error": "保存消息失败"}`, http.StatusInternalServerError)
            return
        }
        
        // 生成AI回复
        aiResponse := generateAIResponse(req.Content)
        
        // 保存AI回复
        aiMsg := &models.ChatMessage{
            SessionID: req.SessionID,
            Role:      "assistant",
            Content:   aiResponse,
        }
        
        if err := storage.CreateMessage(aiMsg); err != nil {
            http.Error(w, `{"error": "保存AI回复失败"}`, http.StatusInternalServerError)
            return
        }
        
        response := map[string]interface{}{
            "message": aiMsg,
            "session_id": req.SessionID,
        }
        
        json.NewEncoder(w).Encode(response)
        return
    }
    
    if r.Method == "GET" {
        // 获取会话消息
        sessionIDStr := r.URL.Query().Get("session_id")
        sessionID, err := strconv.ParseUint(sessionIDStr, 10, 32)
        if err != nil {
            http.Error(w, `{"error": "无效的会话ID"}`, http.StatusBadRequest)
            return
        }
        
        // 检查权限
        session, err := storage.GetSessionByID(uint(sessionID))
        if err != nil || session.UserID != userID {
            http.Error(w, `{"error": "会话不存在或无权访问"}`, http.StatusForbidden)
            return
        }
        
        // 获取该会话的所有消息
        messages, err := storage.GetMessagesBySessionID(uint(sessionID))
        if err != nil {
            http.Error(w, `{"error": "获取消息失败"}`, http.StatusInternalServerError)
            return
        }
        
        json.NewEncoder(w).Encode(messages)
        return
    }
    
    http.Error(w, `{"error": "不支持的请求方法"}`, http.StatusMethodNotAllowed)
}

// ============ 流式聊天处理函数 ============

func streamChatHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    // 解析请求参数
    if r.Method != "POST" {
        http.Error(w, `{"error": "只支持POST方法"}`, http.StatusMethodNotAllowed)
        return
    }
    
    var req struct {
        SessionID uint   `json:"session_id"`
        Content   string `json:"content"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
        return
    }
    
    storage := storage.GetStorage()
    
    // 检查会话权限
    session, err := storage.GetSessionByID(req.SessionID)
    if err != nil || session.UserID != userID {
        http.Error(w, `{"error": "会话不存在或无权访问"}`, http.StatusForbidden)
        return
    }
    
    // 设置SSE响应头
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("Access-Control-Allow-Origin", "*")
    
    // 保存用户消息
    userMsg := &models.ChatMessage{
        SessionID: req.SessionID,
        Role:      "user",
        Content:   req.Content,
    }
    
    if err := storage.CreateMessage(userMsg); err != nil {
        log.Printf("❌ 保存用户消息失败: %v", err)
    }
    
    // 生成AI回复（流式）
    streamAIResponse(w, req.Content, req.SessionID, userID)
}

// 流式生成AI回复
func streamAIResponse(w http.ResponseWriter, question string, sessionID uint, userID uint) {
    // 根据问题生成回复内容
    fullResponse := generateAIResponse(question)
    
    // 模拟逐字输出
    words := []rune(fullResponse)
    
    for i := 0; i < len(words); i++ {
        // 发送一个SSE事件
        fmt.Fprintf(w, "data: %s\n\n", string(words[i]))
        
        // 刷新缓冲区，立即发送到客户端
        if flusher, ok := w.(http.Flusher); ok {
            flusher.Flush()
        }
        
        // 控制输出速度（50ms/字）
        time.Sleep(50 * time.Millisecond)
    }
    
    // 发送结束标记
    fmt.Fprintf(w, "data: [DONE]\n\n")
    if flusher, ok := w.(http.Flusher); ok {
        flusher.Flush()
    }
    
    // 保存完整的AI回复到文件存储
    store := storage.GetStorage()
    aiMsg := &models.ChatMessage{
        SessionID: sessionID,
        Role:      "assistant",
        Content:   fullResponse,
    }
    
    if err := store.CreateMessage(aiMsg); err != nil {
        log.Printf("❌ 保存AI消息失败: %v", err)
    }
    
    log.Printf("✅ 流式回复完成，会话ID: %d, 用户ID: %d, 字数: %d", sessionID, userID, len(words))
}

// ============ 辅助函数 ============

func enableCORS(w http.ResponseWriter) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func getCurrentUserID(r *http.Request) uint {
    // 简化版认证：从Header中获取token
    authHeader := r.Header.Get("Authorization")
    if authHeader == "" {
        return 0
    }
    
    // token格式: "Bearer user-1" 或 "user-1"
    parts := strings.Split(authHeader, " ")
    token := authHeader
    if len(parts) == 2 {
        token = parts[1]
    }
    
    // 解析token: "user-1" -> ID=1
    if strings.HasPrefix(token, "user-") {
        idStr := strings.TrimPrefix(token, "user-")
        id, err := strconv.ParseUint(idStr, 10, 32)
        if err == nil {
            return uint(id)
        }
    }
    
    return 0
}

func generateAIResponse(question string) string {
    // 使用现有的模拟AI逻辑，但适配聊天场景
    log.Printf("🤖 AI收到问题: %s", question)
    
    // 简单的关键词匹配回复
    lowerQ := strings.ToLower(question)
    
    if strings.Contains(lowerQ, "欧姆定律") || strings.Contains(lowerQ, "ohm") {
        return `欧姆定律是电学基本定律之一，描述了电流、电压和电阻之间的关系。

公式：V = I × R

其中：
- V 表示电压（伏特）
- I 表示电流（安培）
- R 表示电阻（欧姆）

应用场景：
1. 计算电路中的电流
2. 确定所需的电阻值
3. 分析串联和并联电路

注意：欧姆定律适用于线性电阻元件，在恒定温度下成立。`
    }
    
    if strings.Contains(lowerQ, "基尔霍夫") || strings.Contains(lowerQ, "kcl") || strings.Contains(lowerQ, "kvl") {
        return `基尔霍夫定律包括两个部分：

1. 基尔霍夫电流定律（KCL）：
   - 在任一节点，流入电流之和等于流出电流之和
   - ∑I_in = ∑I_out

2. 基尔霍夫电压定律（KVL）：
   - 沿任一闭合回路，电压降之和等于零
   - ∑V = 0

应用步骤：
① 标定电流方向
② 列写KCL方程
③ 列写KVL方程
④ 解方程组

这是电路分析的基本工具。`
    }
    
    if strings.Contains(lowerQ, "并联电阻") {
        return `并联电阻的计算：

对于n个电阻并联：
1/R_total = 1/R₁ + 1/R₂ + ... + 1/Rₙ

两个电阻并联的简化公式：
R_total = (R₁ × R₂) / (R₁ + R₂)

特点：
- 总电阻小于任意一个分电阻
- 各电阻两端电压相等
- 总电流等于各支路电流之和

计算示例：
R₁=10Ω, R₂=20Ω 并联：
1/R = 1/10 + 1/20 = 3/20
R = 20/3 ≈ 6.67Ω`
    }
    
    if strings.Contains(lowerQ, "python") {
        return `Python中列表和元组的区别：

1. 可变性：
   - 列表（list）：可变，可以修改元素
   - 元组（tuple）：不可变，创建后不能修改

2. 语法：
   - 列表用方括号：[]，如 [1, 2, 3]
   - 元组用圆括号：()，如 (1, 2, 3)

3. 性能：
   - 元组访问速度更快
   - 列表占用更多内存

4. 使用场景：
   - 列表：需要动态修改的数据集合
   - 元组：固定的数据集合（如坐标、配置）

示例：
# 列表
my_list = [1, 2, 3]
my_list[0] = 10  # 允许

# 元组  
my_tuple = (1, 2, 3)
# my_tuple[0] = 10  # 错误！元组不可变`
    }
    
    // 默认回复
    return `我已经收到你的问题："` + question + `"

我是Scisense AI助手，专注于理工科学习辅导。我可以帮你：

1. 解释物理定律和公式
2. 解答数学问题
3. 分析电路问题
4. 编程相关问题

请具体描述你的问题，我会尽力提供准确、详细的解答。`
}

// ============ 原有的上传处理函数 ============

func uploadHandler(w http.ResponseWriter, r *http.Request) {
    // 添加CORS头
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
    
    if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    
    if r.Method == "GET" {
        fmt.Fprintf(w, `{
            "status": "ready",
            "message": "图片上传接口",
            "usage": "使用POST方法上传图片",
            "field_name": "image",
            "example_curl": "curl -X POST -F 'image=@your_image.jpg' http://localhost:8080/upload",
            "max_size": "10MB"
        }`)
        return
    }
    
    if r.Method == "POST" {
        // POST请求 - 接收上传的图片
        err := r.ParseMultipartForm(10 << 20) // 10MB限制
        if err != nil {
            http.Error(w, `{"error": "文件太大或格式错误"}`, http.StatusBadRequest)
            return
        }
        
        // 获取上传的文件
        file, handler, err := r.FormFile("image")
        if err != nil {
            http.Error(w, `{"error": "请提供名为'image'的文件字段"}`, http.StatusBadRequest)
            return
        }
        defer file.Close()
        
        // 1. 创建上传目录
        uploadDir := "./uploads"
        if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
            os.Mkdir(uploadDir, 0755)
        }
        
        // 2. 生成唯一文件名
        timestamp := time.Now().Format("20060102-150405")
        filename := fmt.Sprintf("upload-%s-%s", timestamp, handler.Filename)
        filepath := filepath.Join(uploadDir, filename)
        
        // 3. 创建目标文件
        dst, err := os.Create(filepath)
        if err != nil {
            http.Error(w, `{"error": "无法创建文件"}`, http.StatusInternalServerError)
            return
        }
        defer dst.Close()
        
        // 4. 拷贝文件内容
        if _, err := io.Copy(dst, file); err != nil {
            http.Error(w, `{"error": "文件保存失败"}`, http.StatusInternalServerError)
            return
        }
        
        // 5. 生成模拟检测结果
        detections := []ai.Detection{
            {
                ClassID:    0,
                ClassName:  "person",
                Confidence: 0.87,
                Box:        [4]int{120, 80, 280, 350},
            },
            {
                ClassID:    2,
                ClassName:  "car",
                Confidence: 0.76,
                Box:        [4]int{350, 120, 520, 280},
            },
        }

        detectionsJSON := ai.FormatDetections(detections)

        fmt.Fprintf(w, `{   
            "status": "success",
            "message": "图片上传并AI分析成功",
            "filename": "%s",
            "saved_as": "%s",
            "size": %d,
            "content_type": "%s",
            "url": "/uploads/%s",
            "timestamp": "%s",
            "ai_model": "YOLOv8n",
            "model_status": "simulation",
            "detections": %s,
            "detection_count": %d,
            "note": "AI检测使用模拟数据"
        }`, handler.Filename, filename, handler.Size, 
        handler.Header.Get("Content-Type"), filename, timestamp,
        detectionsJSON, len(detections))
        return
    }

    http.Error(w, `{"error": "只支持GET和POST方法"}`, http.StatusMethodNotAllowed)
}

    // ============ 知识库处理函数 ============

// kbDocumentsHandler 处理文档列表和上传
func kbDocumentsHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    storage := storage.GetStorage()
    
    switch r.Method {
    case "GET":
        // 获取用户的所有文档
        docs, err := storage.GetDocumentsByUserID(userID)
        if err != nil {
            http.Error(w, `{"error": "获取文档列表失败"}`, http.StatusInternalServerError)
            return
        }
        
        json.NewEncoder(w).Encode(docs)
        
    case "POST":
        // 上传新文档
        kbUploadDocument(w, r, userID)
        
    default:
        http.Error(w, `{"error": "不支持的请求方法"}`, http.StatusMethodNotAllowed)
    }
}

// kbDocumentHandler 处理单个文档操作
func kbDocumentHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    // 从URL路径中提取文档ID
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 5 {
        http.Error(w, `{"error": "无效的文档ID"}`, http.StatusBadRequest)
        return
    }
    
    docIDStr := pathParts[4]
    docID, err := strconv.ParseUint(docIDStr, 10, 32)
    if err != nil {
        http.Error(w, `{"error": "无效的文档ID"}`, http.StatusBadRequest)
        return
    }
    
    storage := storage.GetStorage()
    
    switch r.Method {
    case "GET":
        // 获取文档详情
        doc, err := storage.GetDocumentByID(uint(docID))
        if err != nil {
            http.Error(w, `{"error": "文档不存在"}`, http.StatusNotFound)
            return
        }
        
        // 检查权限
        if doc.UserID != userID {
            http.Error(w, `{"error": "无权访问此文档"}`, http.StatusForbidden)
            return
        }
        
        json.NewEncoder(w).Encode(doc)
        
    case "DELETE":
        // 删除文档
        doc, err := storage.GetDocumentByID(uint(docID))
        if err != nil {
            http.Error(w, `{"error": "文档不存在"}`, http.StatusNotFound)
            return
        }
        
        // 检查权限
        if doc.UserID != userID {
            http.Error(w, `{"error": "无权删除此文档"}`, http.StatusForbidden)
            return
        }
        
        // 删除文件
        if doc.Filepath != "" {
            os.Remove(doc.Filepath)
        }
        
        // 从存储中删除
        if err := storage.DeleteDocument(uint(docID)); err != nil {
            http.Error(w, `{"error": "删除文档失败"}`, http.StatusInternalServerError)
            return
        }
        
        json.NewEncoder(w).Encode(map[string]interface{}{
            "message": "文档删除成功",
            "document_id": docID,
        })
        
    default:
        http.Error(w, `{"error": "不支持的请求方法"}`, http.StatusMethodNotAllowed)
    }
}

// kbUploadDocument 上传文档
func kbUploadDocument(w http.ResponseWriter, r *http.Request, userID uint) {
    w.Header().Set("Content-Type", "application/json")
    
    // 解析multipart表单（10MB限制）
    err := r.ParseMultipartForm(10 << 20)
    if err != nil {
        http.Error(w, `{"error": "文件太大或格式错误"}`, http.StatusBadRequest)
        return
    }
    
    // 获取上传的文件
    file, handler, err := r.FormFile("document")
    if err != nil {
        http.Error(w, `{"error": "请提供名为'document'的文件字段"}`, http.StatusBadRequest)
        return
    }
    defer file.Close()
    
    // 检查文件类型（只支持文本文件）
    contentType := handler.Header.Get("Content-Type")
    if !strings.HasPrefix(contentType, "text/") && 
       !strings.HasPrefix(handler.Filename, ".txt") &&
       !strings.HasPrefix(handler.Filename, ".md") {
        http.Error(w, `{"error": "只支持文本文件 (.txt, .md)"}`, http.StatusBadRequest)
        return
    }
    
    // 生成唯一文件名
    timestamp := time.Now().Format("20060102-150405")
    filename := fmt.Sprintf("doc-%s-%s", timestamp, handler.Filename)
    filepath := filepath.Join("./kb-files", filename)
    
    // 创建目标文件
    dst, err := os.Create(filepath)
    if err != nil {
        http.Error(w, `{"error": "无法创建文件"}`, http.StatusInternalServerError)
        return
    }
    defer dst.Close()
    
    // 拷贝文件内容
    _, err = io.Copy(dst, file)  // 注意：err前面没有冒号，因为err已经声明了
    if err != nil {
    http.Error(w, `{"error": "文件保存失败"}`, http.StatusInternalServerError)
    return
    }
    
    // 读取文件内容（用于搜索）
    contentBytes, err := ioutil.ReadFile(filepath)
    if err != nil {
        http.Error(w, `{"error": "无法读取文件内容"}`, http.StatusInternalServerError)
        return
    }
    content := string(contentBytes)
    
    // 创建文档记录
    storage := storage.GetStorage()
    doc := &models.Document{
        UserID:   userID,
        Filename: handler.Filename,
        Filepath: filepath,
        Filetype: contentType,
        Filesize: handler.Size,
        Content:  content,
        Status:   "uploaded",
    }
    
    if err := storage.CreateDocument(doc); err != nil {
        http.Error(w, `{"error": "创建文档记录失败"}`, http.StatusInternalServerError)
        return
    }
    
    // 异步处理文档（分块和索引）
    go func() {
        if err := storage.ProcessDocument(doc.ID); err != nil {
            log.Printf("❌ 文档处理失败 (ID: %d): %v", doc.ID, err)
            // 更新文档状态为错误
            doc.Status = "error"
            doc.ErrorMsg = err.Error()
            storage.UpdateDocument(doc)
        }
    }()
    
    response := map[string]interface{}{
        "message": "文档上传成功",
        "document": map[string]interface{}{
            "id":        doc.ID,
            "filename":  doc.Filename,
            "filesize":  doc.Filesize,
            "filetype":  doc.Filetype,
            "status":    doc.Status,
            "created_at": doc.CreatedAt,
        },
        "note": "文档正在后台处理中，稍后即可搜索",
    }
    
    json.NewEncoder(w).Encode(response)
}

// kbSearchHandler 搜索文档
func kbSearchHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    if r.Method != "POST" {
        http.Error(w, `{"error": "只支持POST方法"}`, http.StatusMethodNotAllowed)
        return
    }
    
    var req struct {
        Query string `json:"query"`
        Limit int    `json:"limit"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
        return
    }
    
    if req.Query == "" {
        http.Error(w, `{"error": "搜索内容不能为空"}`, http.StatusBadRequest)
        return
    }
    
    if req.Limit == 0 {
        req.Limit = 10 // 默认限制10个结果
    }
    
    storage := storage.GetStorage()
    results, err := storage.SearchDocuments(req.Query, userID, req.Limit)
    if err != nil {
        http.Error(w, `{"error": "搜索失败"}`, http.StatusInternalServerError)
        return
    }
    
    response := map[string]interface{}{
        "query":   req.Query,
        "results": results,
        "count":   len(results),
    }
    
    json.NewEncoder(w).Encode(response)
}

// kbProcessHandler 处理文档（手动触发）
func kbProcessHandler(w http.ResponseWriter, r *http.Request) {
    enableCORS(w)
    
    // 简单验证
    userID := getCurrentUserID(r)
    if userID == 0 {
        http.Error(w, `{"error": "未授权"}`, http.StatusUnauthorized)
        return
    }
    
    if r.Method != "POST" {
        http.Error(w, `{"error": "只支持POST方法"}`, http.StatusMethodNotAllowed)
        return
    }
    
    var req struct {
        DocumentID uint `json:"document_id"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, `{"error": "JSON解析失败"}`, http.StatusBadRequest)
        return
    }
    
    storage := storage.GetStorage()
    
    // 检查权限
    doc, err := storage.GetDocumentByID(req.DocumentID)
    if err != nil {
        http.Error(w, `{"error": "文档不存在"}`, http.StatusNotFound)
        return
    }
    
    if doc.UserID != userID {
        http.Error(w, `{"error": "无权处理此文档"}`, http.StatusForbidden)
        return
    }
    
    // 处理文档
    if err := storage.ProcessDocument(req.DocumentID); err != nil {
        http.Error(w, fmt.Sprintf(`{"error": "处理失败: %v"}`, err), http.StatusInternalServerError)
        return
    }
    
    response := map[string]interface{}{
        "message": "文档处理完成",
        "document_id": req.DocumentID,
        "status": "processed",
    }
    
    json.NewEncoder(w).Encode(response)
}