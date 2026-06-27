package raftpay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RaftPayClient 商户 API 客户端
//
// 支持接口:
//  1. 代收订单创建  POST /order/api/merchant/v1/order/pay
//  2. 代付订单创建  POST /order/api/merchant/v1/order/payout
//  3. 订单状态查询  GET  /order/api/merchant/v1/order/status
//  4. 余额查询      GET  /order/api/merchant/v1/account/balance
type RaftPayClient struct {
	MerchantId         string
	MerchantPrivateKey string
	ApiBaseUrl         string
	Timeout            int // 请求超时秒数
}

// NewRaftPayClient 创建商户 API 客户端
func NewRaftPayClient(merchantId, merchantPrivateKey, apiBaseUrl string) *RaftPayClient {
	return &RaftPayClient{
		MerchantId:         merchantId,
		MerchantPrivateKey: merchantPrivateKey,
		ApiBaseUrl:         strings.TrimRight(apiBaseUrl, "/"),
		Timeout:            30,
	}
}

// ========================================================================
// 1. 代收订单创建
// ========================================================================

// CreateDeposit 创建代收订单
//
// 参数:
//   - merchantOrderNo string 必填 商户订单号（最大60字符）
//   - amount          string 必填 金额，如 "100" 或 "100.00"
//   - notifyUrl       string 必填 回调地址（最大150字符）
//   - currency        string 必填 固定 PKR
//   - payType         string 必填 EASYPAISA 或 JAZZCASH
//   - description     string 选填 订单描述
//   - payerMobile     string 必填 格式 03xxxxxxxxx
//   - returnUrl       string 选填 支付完成后跳转地址
//   - directMode      number 选填 0=收银台模式，1=直连模式（推荐）
func (c *RaftPayClient) CreateDeposit(params map[string]interface{}) (map[string]interface{}, error) {
	apiUrl := c.ApiBaseUrl + "/order/api/merchant/v1/order/pay"
	return c.postEncrypted(apiUrl, params)
}

// ========================================================================
// 2. 代付订单创建
// ========================================================================

// CreatePayout 创建代付订单
//
// 参数:
//   - merchantOrderNo string 必填 商户订单号
//   - amount          string 必填 金额
//   - notifyUrl       string 必填 回调地址
//   - payoutMethod    string 必填 MWALLET 或 IBFT
//   - payerMobile     string 必填 格式 03xxxxxxxxx
//   - currency        string 选填 固定 PKR
//   - payType         string 条件 MWALLET 时必填: EASYPAISA 或 JAZZCASH
//   - accountNumber   string 条件 IBFT 时必填
//   - accountName     string 条件 IBFT 时必填
//   - bankCode        string 条件 IBFT 时必填
//   - description     string 选填
func (c *RaftPayClient) CreatePayout(params map[string]interface{}) (map[string]interface{}, error) {
	apiUrl := c.ApiBaseUrl + "/order/api/merchant/v1/order/payout"
	return c.postEncrypted(apiUrl, params)
}

// ========================================================================
// 3. 订单状态查询（代收/代付共用）
// ========================================================================

// QueryOrderStatus 查询订单状态
//
// 返回 data.status: 0=待支付 1=处理中 2=成功 3=失败
func (c *RaftPayClient) QueryOrderStatus(merchantOrderNo string) (map[string]interface{}, error) {
	apiUrl := c.ApiBaseUrl + "/order/api/merchant/v1/order/status"
	data := map[string]interface{}{
		"merchantOrderNo": merchantOrderNo,
		"timestamp":       time.Now().Unix(),
	}
	return c.getEncrypted(apiUrl, data)
}

// ========================================================================
// 4. 余额查询
// ========================================================================

// QueryBalance 查询商户余额
//
// 返回 data 包含 availableMoney, frozenMoney, unsettledMoney
func (c *RaftPayClient) QueryBalance() (map[string]interface{}, error) {
	apiUrl := c.ApiBaseUrl + "/order/api/merchant/v1/account/balance"
	data := map[string]interface{}{
		"timestamp": time.Now().Unix(),
	}
	return c.getEncrypted(apiUrl, data)
}

// ========================================================================
// 内部方法
// ========================================================================

// postEncrypted POST 请求（加密业务数据）
func (c *RaftPayClient) postEncrypted(apiUrl string, bizData map[string]interface{}) (map[string]interface{}, error) {
	bizJSON, err := json.Marshal(bizData)
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}

	encryptedData, err := EncryptWithPrivateKey(string(bizJSON), c.MerchantPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密失败: %w", err)
	}

	requestBody := map[string]interface{}{
		"merchantId": c.MerchantId,
		"data":       encryptedData,
		"timestamp":  time.Now().Unix(),
	}

	return c.httpPost(apiUrl, requestBody)
}

// getEncrypted GET 请求（加密业务数据作为 query 参数）
func (c *RaftPayClient) getEncrypted(apiUrl string, bizData map[string]interface{}) (map[string]interface{}, error) {
	bizJSON, err := json.Marshal(bizData)
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}

	encryptedData, err := EncryptWithPrivateKey(string(bizJSON), c.MerchantPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密失败: %w", err)
	}

	params := url.Values{}
	params.Set("merchantId", c.MerchantId)
	params.Set("data", encryptedData)

	return c.httpGet(apiUrl + "?" + params.Encode())
}

// httpPost 发送 POST 请求
func (c *RaftPayClient) httpPost(apiUrl string, body map[string]interface{}) (map[string]interface{}, error) {
	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}

	client := &http.Client{Timeout: time.Duration(c.Timeout) * time.Second}
	req, err := http.NewRequest("POST", apiUrl, bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求创建失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "RaftPay-SDK-Go/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("JSON 解析失败, HTTP %d, 响应: %s", resp.StatusCode, string(respBody))
	}

	return result, nil
}

// httpGet 发送 GET 请求
func (c *RaftPayClient) httpGet(apiUrl string) (map[string]interface{}, error) {
	client := &http.Client{Timeout: time.Duration(c.Timeout) * time.Second}
	req, err := http.NewRequest("GET", apiUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求创建失败: %w", err)
	}
	req.Header.Set("User-Agent", "RaftPay-SDK-Go/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("JSON 解析失败, HTTP %d, 响应: %s", resp.StatusCode, string(respBody))
	}

	return result, nil
}
