//ai图片检测服务，目前是基本功能，后续可考虑升级为更复杂的结构

package service

import (
    "go-ai-backend/internal/ai"
    "image"
    "log"
)

type DetectionService struct {
    detector ai.Detector
}

func NewDetectionService(modelPath string) (*DetectionService, error) {
    log.Println("🛠️ 创建AI检测服务...")
    
    // 使用模拟检测器
    detector, err := ai.NewMockDetector(modelPath)
    if err != nil {
        return nil, err
    }
    
    return &DetectionService{
        detector: detector,
    }, nil
}

// DetectImage 执行图片检测
func (s *DetectionService) DetectImage(img image.Image) ([]ai.Detection, error) {
    log.Println("🎯 开始AI图片检测...")
    
    detections, err := s.detector.Detect(img)
    if err != nil {
        log.Printf("❌ AI检测失败: %v", err)
        return nil, err
    }
    
    return detections, nil
}

func (s *DetectionService) Close() {
    s.detector.Close()
}