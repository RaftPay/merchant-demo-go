package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/RaftPay/merchant-demo-go/raftpay"
)

// RaftPay 回调通知接收端
//
// 部署说明:
//   将此服务部署到可被外网访问的地址，并在创建订单时将该地址作为 notifyUrl 传入。
//
// 启动方式:
//   go run ./callback
//
// 回调数据格式:
//   POST body: {"data": "Base64编码的RSA加密数据"}
//   使用平台公钥解密后得到业务数据 JSON
//
// 解密后字段:
//   - orderId          string 平台订单号
//   - merchantOrderNo  string 商户订单号
//   - orderType        string PayIn(代收) 或 PayOut(代付)
//   - amount           string 订单金额
//   - fee              string 手续费
//   - status           number 2=成功, 3=失败
//   - payType          string 支付类型
//   - currency         string 货币代码
//   - processCurrency  string 实际支付货币
//   - processAmount    string 实际支付金额
//   - merchantCustomize string 自定义字段（原样返回）
//   - createTime       number 毫秒时间戳
//
// 响应要求:
//   HTTP 200，返回 "success" 字符串。否则平台会重试（最多10次，约48小时）。

var platformPublicKey string

func main() {
	// ============================================================
	// 1. 加载配置
	// ============================================================
	configPath := filepath.Join(filepath.Dir(os.Args[0]), "..", "config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "config.json"
	}

	config, err := raftpay.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		fmt.Println("请先复制 config.example.json 为 config.json 并填入真实凭证")
		os.Exit(1)
	}

	platformPublicKey = config.PlatformPublicKey
	port := config.CallbackPort
	if port == 0 {
		port = 8080
	}

	// ============================================================
	// 2. 创建 HTTP 服务
	// ============================================================
	http.HandleFunc("/", handleCallback)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("[RaftPay Callback] 回调服务已启动，监听端口: %d\n", port)
	log.Printf("[RaftPay Callback] 回调地址: http://localhost:%d/\n", port)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	// 非 POST 请求直接返回 success
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}

	// ============================================================
	// 3. 解析请求体
	// ============================================================
	rawBody, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("[RaftPay Callback] 读取请求体失败: %v\n", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}
	defer r.Body.Close()

	var body map[string]interface{}
	if err := json.Unmarshal(rawBody, &body); err != nil {
		log.Printf("[RaftPay Callback] JSON 解析失败: %s\n", string(rawBody))
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}

	dataStr, ok := body["data"].(string)
	if !ok || dataStr == "" {
		log.Println("[RaftPay Callback] 缺少 data 字段")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}

	// ============================================================
	// 4. 使用平台公钥解密
	// ============================================================
	decrypted, err := raftpay.DecryptWithPublicKey(dataStr, platformPublicKey)
	if err != nil {
		log.Printf("[RaftPay Callback] 解密失败: %v\n", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}

	var notice map[string]interface{}
	if err := json.Unmarshal([]byte(decrypted), &notice); err != nil {
		log.Printf("[RaftPay Callback] JSON 解析失败: %s\n", decrypted)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "success")
		return
	}

	// ============================================================
	// 5. 处理业务逻辑
	// ============================================================
	orderId := getString(notice, "orderId")
	merchantOrderNo := getString(notice, "merchantOrderNo")
	orderType := getString(notice, "orderType") // PayIn 或 PayOut
	status := toInt(notice["status"])            // 2=成功, 3=失败
	amount := getString(notice, "amount")
	fee := getString(notice, "fee")

	log.Printf("[RaftPay Callback] orderId=%s merchantOrderNo=%s type=%s status=%d amount=%s fee=%s\n",
		orderId, merchantOrderNo, orderType, status, amount, fee)

	// 注意: 必须做幂等性判断，同一订单可能收到多次回调
	// 建议根据 merchantOrderNo 查询本地订单状态，已处理则直接返回 success

	switch status {
	case 2:
		// ===== 支付成功 =====
		// TODO: 更新本地订单状态为成功
		// TODO: 代收 — 给用户加款 / 代付 — 确认打款完成
		log.Printf("[RaftPay Callback] 订单 %s 支付成功\n", merchantOrderNo)

	case 3:
		// ===== 支付失败 =====
		// TODO: 更新本地订单状态为失败
		// TODO: 代付失败 — 解冻用户余额
		log.Printf("[RaftPay Callback] 订单 %s 支付失败\n", merchantOrderNo)

	default:
		log.Printf("[RaftPay Callback] 订单 %s 未知状态: %d\n", merchantOrderNo, status)
	}

	// ============================================================
	// 6. 必须返回 "success"，否则平台会重试
	// ============================================================
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "success")
}

// getString 安全获取 map 中的字符串值
func getString(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	return s
}

// toInt 将 JSON 数字（float64）转为 int
func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return -1
	}
}
