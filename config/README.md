# 配置说明

## 微信（方案 B：H5 + 小程序）

- **H5（公众号网页授权）**：填 `wechat.official_account` 的 `app_id`、`app_secret`。  
  用户在微信内打开 H5 页 → 跳转公众号授权 → 回调带 `code` → 后端用 `oauth2/access_token` 换 openid。

- **小程序**：填 `wechat.miniprogram` 的 `app_id`、`app_secret`。  
  前端 `wx.login` 拿 code → 后端用 `jscode2session` 换 openid。

- **登录接口**：`POST /api/user/register`  
  - body：`{ "code": "xxx", "platform": "h5" | "mp" }`  
  - `platform` 默认 `h5`。H5 传 `h5`，小程序传 `mp`。

## H5 使用流程

1. 在 `config/dev.yaml`（或 `prod.yaml`）中配置 `wechat.official_account.app_id`、`app_secret`。
2. H5 前端在微信内打开授权页 → 调 `GET /api/wechat/auth/url?redirectUrl=...` 取授权 URL → 跳转微信授权。
3. 授权后微信重定向回 `redirectUrl?code=xxx&state=STATE`。
4. 前端拿 `code`，调 `POST /api/user/register`，body `{ "code": "xxx", "platform": "h5" }` 完成注册。
