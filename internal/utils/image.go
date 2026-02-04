package utils

import (
    "bytes"
    "image"
    "image/jpeg"
    "image/png"
    "log"
)

// DecodeImage 解码上传的图片数据（简化版）
func DecodeImage(data []byte) (image.Image, error) {
    // 尝试解码为JPEG
    img, err := jpeg.Decode(bytes.NewReader(data))
    if err == nil {
        log.Println("📷 图片格式: JPEG")
        return img, nil
    }
    
    // 尝试解码为PNG
    img, err = png.Decode(bytes.NewReader(data))
    if err == nil {
        log.Println("📷 图片格式: PNG")
        return img, nil
    }
    
    return nil, err
}

// GetImageInfo 获取图片信息（简化版）
func GetImageInfo(img image.Image) map[string]interface{} {
    bounds := img.Bounds()
    return map[string]interface{}{
        "width":  bounds.Dx(),
        "height": bounds.Dy(),
        "format": "decoded",
    }
}