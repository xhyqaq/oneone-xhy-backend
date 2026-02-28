package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"oneone-backend/config"
	"sync"
	"time"
)

type WeChatSession struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

var (
	cachedAccessToken string
	tokenExpireTime   time.Time
	tokenMutex        sync.Mutex
)

func Code2Session(code string) (*WeChatSession, error) {
	cfg := config.GetConfig()
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		cfg.WeChatAppID,
		cfg.WeChatAppSecret,
		code,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to request wechat api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var session WeChatSession
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if session.ErrCode != 0 {
		return nil, fmt.Errorf("wechat api error: %s", session.ErrMsg)
	}

	return &session, nil
}

// GetAccessToken 获取微信 access_token（带缓存）
func GetAccessToken() (string, error) {
	tokenMutex.Lock()
	defer tokenMutex.Unlock()

	// 如果缓存的 token 还有效（提前 5 分钟过期），直接返回
	if cachedAccessToken != "" && time.Now().Before(tokenExpireTime.Add(-5*time.Minute)) {
		return cachedAccessToken, nil
	}

	// 获取新的 access_token
	cfg := config.GetConfig()
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		cfg.WeChatAppID,
		cfg.WeChatAppSecret,
	)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to request wechat api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var tokenResp AccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if tokenResp.ErrCode != 0 {
		return "", fmt.Errorf("wechat api error: code=%d, msg=%s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	// 缓存 token
	cachedAccessToken = tokenResp.AccessToken
	tokenExpireTime = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	return cachedAccessToken, nil
}

// GenerateQRCode 生成小程序码
func GenerateQRCode(scene, page string) ([]byte, error) {
	accessToken, err := GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/getwxacodeunlimit?access_token=%s", accessToken)

	requestBody := map[string]interface{}{
		"scene":      scene,
		"width":      280,
		"check_path": false,
	}
	if page != "" {
		requestBody["page"] = page
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to request wechat api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 检查是否返回错误（如果是 JSON 格式说明出错了）
	var errResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat api error: code=%d, msg=%s", errResp.ErrCode, errResp.ErrMsg)
	}

	return body, nil
}
