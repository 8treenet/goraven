package agent

import "strings"

// 媒体类型常量（附件直发模式判定使用）
const (
	MediaTypeImage = "image"
	MediaTypeVideo = "video"
	MediaTypeAudio = "audio"
)

var (
	imageExts = map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
		".bmp": true, ".webp": true, ".svg": true, ".tiff": true, ".ico": true,
	}
	videoExts = map[string]bool{
		".mp4": true, ".avi": true, ".mov": true, ".mkv": true,
		".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
	}
	audioExts = map[string]bool{
		".mp3": true, ".wav": true, ".flac": true, ".aac": true,
		".ogg": true, ".wma": true, ".m4a": true, ".opus": true,
	}
)

// ClassifyMediaType 根据扩展名判断媒体类型（image/video/audio），非媒体返回空字符串。
// 供 backend 附件直发判定复用。
func ClassifyMediaType(ext string) string {
	ext = strings.ToLower(ext)
	switch {
	case imageExts[ext]:
		return MediaTypeImage
	case videoExts[ext]:
		return MediaTypeVideo
	case audioExts[ext]:
		return MediaTypeAudio
	}
	return ""
}
