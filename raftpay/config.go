package raftpay

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
)

// Config 商户配置
type Config struct {
	MerchantId         string `json:"merchantId"`         // 平台分配的商户 ID
	MerchantPrivateKey string `json:"merchantPrivateKey"` // 商户 RSA 私钥（Base64 编码，PKCS8 格式）
	PlatformPublicKey  string `json:"platformPublicKey"`  // 平台 RSA 公钥（Base64 编码，X509 格式）
	ApiBaseUrl         string `json:"apiBaseUrl"`         // API 地址（不带末尾斜杠）
	NotifyUrl          string `json:"notifyUrl"`          // 回调通知地址
	ReturnUrl          string `json:"returnUrl"`          // 支付完成后跳转地址（可选）
	CallbackPort       int    `json:"callbackPort"`       // 回调服务监听端口
}

// LoadConfig 从 JSON 文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}
