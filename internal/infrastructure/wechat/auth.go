package wechat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"wx-book-gift/pkg/config"
)

// WechatAuth 微信授权服务
type WechatAuth struct {
	appID     string
	appSecret string
}

// NewWechatAuth 创建微信授权服务
func NewWechatAuth(cfg *config.Config) *WechatAuth {
	return &WechatAuth{
		appID:     cfg.Wechat.AppID,
		appSecret: cfg.Wechat.AppSecret,
	}
}

// GetAuthURL 生成微信授权URL
func (w *WechatAuth) GetAuthURL(redirectURI string) string {
	baseURL := "https://open.weixin.qq.com/connect/oauth2/authorize"
	params := url.Values{}
	params.Set("appid", w.appID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "snsapi_base")
	params.Set("state", "STATE")
	
	return fmt.Sprintf("%s?%s#wechat_redirect", baseURL, params.Encode())
}

// GetOpenIDByCode 用code换取openid和用户信息
func (w *WechatAuth) GetOpenIDByCode(code string) (openid, nickname, avatar string, err error) {
	// 第一步：用code换取access_token
	accessTokenURL := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		w.appID, w.appSecret, code,
	)

	resp, err := http.Get(accessTokenURL)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get access token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to read response: %w", err)
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		OpenID       string `json:"openid"`
		Scope        string `json:"scope"`
		ErrCode      int    `json:"errcode"`
		ErrMsg       string `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", "", "", fmt.Errorf("failed to parse token response: %w", err)
	}

	if tokenResp.ErrCode != 0 {
		return "", "", "", fmt.Errorf("wechat api error: %d, %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	openid = tokenResp.OpenID

	// 第二步：用access_token获取用户信息（snsapi_base只能获取openid，如果需要昵称和头像需要使用snsapi_userinfo）
	// 这里简化处理，只返回openid，昵称和头像在用户注册时通过其他方式获取
	// 如果需要获取昵称和头像，需要修改scope为snsapi_userinfo，并调用用户信息接口
	nickname = ""
	avatar = ""

	return openid, nickname, avatar, nil
}
