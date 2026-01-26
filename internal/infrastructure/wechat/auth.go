package wechat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"wx-book-gift/pkg/config"
)

// WechatAuth 微信授权服务（方案B：H5 公众号 + 小程序）
type WechatAuth struct {
	oaAppID     string
	oaAppSecret string
	mpAppID     string
	mpAppSecret string
}

// NewWechatAuth 创建微信授权服务
func NewWechatAuth(cfg *config.Config) *WechatAuth {
	return &WechatAuth{
		oaAppID:     cfg.Wechat.OfficialAccount.AppID,
		oaAppSecret: cfg.Wechat.OfficialAccount.AppSecret,
		mpAppID:     cfg.Wechat.Miniprogram.AppID,
		mpAppSecret: cfg.Wechat.Miniprogram.AppSecret,
	}
}

// GetAuthURL 生成微信授权 URL（公众号 H5 网页授权）
func (w *WechatAuth) GetAuthURL(redirectURI string) string {
	baseURL := "https://open.weixin.qq.com/connect/oauth2/authorize"
	params := url.Values{}
	params.Set("appid", w.oaAppID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "snsapi_base")
	params.Set("state", "STATE")

	return fmt.Sprintf("%s?%s#wechat_redirect", baseURL, params.Encode())
}

// GetOpenIDByCodeH5 公众号 H5：用 OAuth code 换 openid（oauth2/access_token）
func (w *WechatAuth) GetOpenIDByCodeH5(code string) (openid, nickname, avatar string, err error) {
	u := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		url.QueryEscape(w.oaAppID), url.QueryEscape(w.oaAppSecret), url.QueryEscape(code),
	)
	return w.fetchOpenID(u, "H5 oauth2")
}

// GetOpenIDByCodeMP 小程序：用 wx.login 的 code 换 openid（jscode2session）
func (w *WechatAuth) GetOpenIDByCodeMP(code string) (openid, nickname, avatar string, err error) {
	u := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		url.QueryEscape(w.mpAppID), url.QueryEscape(w.mpAppSecret), url.QueryEscape(code),
	)
	return w.fetchOpenID(u, "MP jscode2session")
}

func (w *WechatAuth) fetchOpenID(apiURL, label string) (openid, nickname, avatar string, err error) {
	resp, err := http.Get(apiURL)
	if err != nil {
		return "", "", "", fmt.Errorf("%s: failed to request: %w", label, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", fmt.Errorf("%s: failed to read response: %w", label, err)
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		OpenID       string `json:"openid"`
		Scope        string `json:"scope"`
		SessionKey   string `json:"session_key"`
		UnionID      string `json:"unionid"`
		ErrCode      int    `json:"errcode"`
		ErrMsg       string `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", "", "", fmt.Errorf("%s: failed to parse response: %w", label, err)
	}

	if tokenResp.ErrCode != 0 {
		return "", "", "", fmt.Errorf("%s: wechat api error %d, %s", label, tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	return tokenResp.OpenID, "", "", nil
}
