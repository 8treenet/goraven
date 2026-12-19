package util

import "unicode/utf8"

// EstimateTokens 估算一段文本的 token 数，对中英文混合内容做自适应：
// 英文等 ASCII 主导文本沿用 bytes/4 的经验公式，中文等多字节主导文本按 rune*1.5 估算。
// 压缩、剪枝与请求预检共用这一启发式，保证各处的 token 口径一致。
func EstimateTokens(s string) int {
	byteLen := len(s)
	runeLen := utf8.RuneCountInString(s)
	if byteLen > runeLen*2 {
		return runeLen * 3 / 2
	}
	return (byteLen + 3) / 4
}
