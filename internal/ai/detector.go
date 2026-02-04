package ai

import (
    "fmt"
    "image"
    "log"
    "math/rand"
    "time"
)

// Detection 检测结果
type Detection struct {
    ClassID     int       `json:"class_id"`
    ClassName   string    `json:"class_name"`
    Confidence  float32   `json:"confidence"`
    Box         [4]int    `json:"box"`  // [x1, y1, x2, y2]
}

// Detector AI检测器接口
type Detector interface {
    Detect(img image.Image) ([]Detection, error)
    Close() error
}

// MockDetector 模拟检测器
type MockDetector struct {
    modelPath string
}

// COCO数据集80个类别
var cocoClasses = []string{
    "person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat",
    "traffic light", "fire hydrant", "stop sign", "parking meter", "bench", "bird", "cat",
    "dog", "horse", "sheep", "cow", "elephant", "bear", "zebra", "giraffe", "backpack",
    "umbrella", "handbag", "tie", "suitcase", "frisbee", "skis", "snowboard", "sports ball",
    "kite", "baseball bat", "baseball glove", "skateboard", "surfboard", "tennis racket",
    "bottle", "wine glass", "cup", "fork", "knife", "spoon", "bowl", "banana", "apple",
    "sandwich", "orange", "broccoli", "carrot", "hot dog", "pizza", "donut", "cake", "chair",
    "couch", "potted plant", "bed", "dining table", "toilet", "tv", "laptop", "mouse",
    "remote", "keyboard", "cell phone", "microwave", "oven", "toaster", "sink", "refrigerator",
    "book", "clock", "vase", "scissors", "teddy bear", "hair drier", "toothbrush",
}

// NewMockDetector 创建模拟检测器
func NewMockDetector(modelPath string) (*MockDetector, error) {
    log.Printf("🤖 初始化模拟AI检测器")
    log.Printf("📁 模型路径: %s", modelPath)
    log.Printf("📝 模式: 模拟检测 (使用占位模型文件)")
    
    return &MockDetector{
        modelPath: modelPath,
    }, nil
}

// Detect 模拟检测（智能生成检测框）
func (d *MockDetector) Detect(img image.Image) ([]Detection, error) {
    bounds := img.Bounds()
    width := bounds.Dx()
    height := bounds.Dy()
    
    log.Printf("🔍 AI检测中... 图片尺寸: %dx%d", width, height)
    log.Printf("📊 使用模型: %s", d.modelPath)
    
    // 模拟处理时间
    time.Sleep(300 * time.Millisecond)
    
    // 根据图片大小智能生成检测框
    rand.Seed(time.Now().UnixNano())
    var detections []Detection
    
    // 随机生成1-5个检测结果
    numDetections := rand.Intn(5) + 1
    
    for i := 0; i < numDetections; i++ {
        // 随机选择类别
        classID := rand.Intn(len(cocoClasses))
        
        // 随机生成位置和大小（不超过图片边界）
        boxWidth := rand.Intn(width/3) + width/10
        boxHeight := rand.Intn(height/3) + height/10
        x1 := rand.Intn(width - boxWidth)
        y1 := rand.Intn(height - boxHeight)
        x2 := x1 + boxWidth
        y2 := y1 + boxHeight
        
        // 随机置信度 (0.5-0.95)
        confidence := 0.5 + rand.Float32()*0.45
        
        detections = append(detections, Detection{
            ClassID:    classID,
            ClassName:  cocoClasses[classID],
            Confidence: confidence,
            Box:        [4]int{x1, y1, x2, y2},
        })
    }
    
    log.Printf("✅ AI检测完成，发现 %d 个物体", len(detections))
    
    // 打印检测结果
    for i, det := range detections {
        log.Printf("   %d. %s (%.2f) - 位置: [%d, %d, %d, %d]", 
            i+1, det.ClassName, det.Confidence, 
            det.Box[0], det.Box[1], det.Box[2], det.Box[3])
    }
    
    return detections, nil
}

func (d *MockDetector) Close() error {
    log.Println("🔄 清理AI检测器资源")
    return nil
}

// FormatDetections 格式化检测结果为JSON字符串
func FormatDetections(detections []Detection) string {
    if len(detections) == 0 {
        return "[]"
    }
    
    result := "["
    for i, det := range detections {
        if i > 0 {
            result += ","
        }
        result += fmt.Sprintf(
            `{"class_id":%d,"class_name":"%s","confidence":%.2f,"box":[%d,%d,%d,%d]}`,
            det.ClassID, det.ClassName, det.Confidence,
            det.Box[0], det.Box[1], det.Box[2], det.Box[3],
        )
    }
    result += "]"
    return result
}