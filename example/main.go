package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/RaftPay/merchant-demo-go/raftpay"
)

// RaftPay 全部接口调用示例
//
// 使用方法:
//   1. 复制 config.example.json 为 config.json 并填入真实凭证
//   2. go run ./example

func main() {
	// ============================================================
	// 加载配置
	// ============================================================
	configPath := filepath.Join(filepath.Dir(os.Args[0]), "..", "config.json")
	// 开发模式下直接使用相对路径
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "config.json"
	}

	config, err := raftpay.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		fmt.Println("请先复制 config.example.json 为 config.json 并填入真实凭证")
		os.Exit(1)
	}

	client := raftpay.NewRaftPayClient(
		config.MerchantId,
		config.MerchantPrivateKey,
		config.ApiBaseUrl,
	)

	statusMap := map[int]string{
		0: "待支付",
		1: "处理中",
		2: "成功",
		3: "失败",
	}

	// ============================================================
	// 1. 查询余额
	// ============================================================
	fmt.Println("========== 1. 查询余额 ==========")
	result, err := client.QueryBalance()
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		fmt.Printf("可用余额: %v PKR\n", data["availableMoney"])
		fmt.Printf("冻结金额: %v PKR\n", data["frozenMoney"])
		fmt.Printf("未结算:   %v PKR\n", data["unsettledMoney"])
	} else {
		fmt.Printf("查询失败: %v\n", result["message"])
	}
	fmt.Println()

	// ============================================================
	// 2. 创建代收订单（推荐直连模式）
	// ============================================================
	fmt.Println("========== 2. 创建代收订单（推荐直连模式） ==========")
	depositOrderNo := fmt.Sprintf("DEP%d%s", time.Now().Unix(), randomHex(4))
	result, err = client.CreateDeposit(map[string]interface{}{
		"merchantOrderNo": depositOrderNo,
		"amount":          "100",
		"currency":        "PKR",
		"payType":         "JAZZCASH",
		"payerMobile":     "03001234567",
		"payerEmail":      "test@example.com",
		"payerName":       "Test User",
		"customerIp":      "1.2.3.4",
		"notifyUrl":       config.NotifyUrl,
		"returnUrl":       config.ReturnUrl,
		"description":     "Test deposit - direct mode",
		"directMode":      1,
	})
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		fmt.Println("订单创建成功! (推荐直连模式，无收银台链接)")
		fmt.Printf("平台订单号: %v\n", data["orderId"])
		fmt.Printf("商户订单号: %v\n", data["merchantOrderNo"])
		status := toInt(data["status"])
		statusText := statusMap[status]
		if statusText == "" {
			statusText = "未知"
		}
		fmt.Printf("订单状态:   %v (%s)\n", data["status"], statusText)
	} else {
		fmt.Printf("创建失败: %v (code: %v)\n", result["message"], result["result"])
	}
	fmt.Println()

	// ============================================================
	// 2b. 创建代收订单（收银台模式，可选）
	// ============================================================
	fmt.Println("========== 2b. 创建代收订单（收银台模式，可选） ==========")
	cashierOrderNo := fmt.Sprintf("DEP%d%sC", time.Now().Unix(), randomHex(4))
	result, err = client.CreateDeposit(map[string]interface{}{
		"merchantOrderNo": cashierOrderNo,
		"amount":          "100",
		"currency":        "PKR",
		"payType":         "JAZZCASH",
		"payerMobile":     "03001234567",
		"payerEmail":      "test@example.com",
		"payerName":       "Test User",
		"customerIp":      "1.2.3.4",
		"notifyUrl":       config.NotifyUrl,
		"returnUrl":       config.ReturnUrl,
		"description":     "Test deposit - cashier mode",
		"directMode":      0,
	})
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		fmt.Println("订单创建成功! (收银台模式)")
		fmt.Printf("平台订单号: %v\n", data["orderId"])
		fmt.Printf("商户订单号: %v\n", data["merchantOrderNo"])
		fmt.Printf("收银台链接: %v\n", data["payUrl"])
		status := toInt(data["status"])
		statusText := statusMap[status]
		if statusText == "" {
			statusText = "未知"
		}
		fmt.Printf("订单状态:   %v (%s)\n", data["status"], statusText)
	} else {
		fmt.Printf("创建失败: %v (code: %v)\n", result["message"], result["result"])
	}
	fmt.Println()

	// ============================================================
	// 4. 创建代付订单（手机钱包 MWALLET）
	// ============================================================
	fmt.Println("========== 4. 创建代付订单 (MWALLET) ==========")
	payoutOrderNo := fmt.Sprintf("WDR%d%s", time.Now().Unix(), randomHex(4))
	result, err = client.CreatePayout(map[string]interface{}{
		"merchantOrderNo": payoutOrderNo,
		"amount":          "100",
		"currency":        "PKR",
		"payoutMethod":    "MWALLET",
		"payType":         "JAZZCASH",
		"payerMobile":     "03001234567",
		"customerIp":      "1.2.3.4",
		"notifyUrl":       config.NotifyUrl,
		"description":     "Test payout - wallet",
	})
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		fmt.Println("代付订单创建成功!")
		fmt.Printf("平台订单号: %v\n", data["orderId"])
		status := toInt(data["status"])
		statusText := statusMap[status]
		if statusText == "" {
			statusText = "未知"
		}
		fmt.Printf("订单状态:   %v (%s)\n", data["status"], statusText)
	} else {
		fmt.Printf("创建失败: %v (code: %v)\n", result["message"], result["result"])
	}
	fmt.Println()

	// ============================================================
	// 5. 创建代付订单（银行转账 IBFT）
	// ============================================================
	fmt.Println("========== 5. 创建代付订单 (IBFT) ==========")
	ibftOrderNo := fmt.Sprintf("WDR%d%sB", time.Now().Unix(), randomHex(4))
	result, err = client.CreatePayout(map[string]interface{}{
		"merchantOrderNo": ibftOrderNo,
		"amount":          "500",
		"currency":        "PKR",
		"payoutMethod":    "IBFT",
		"payerMobile":     "03001234567",
		"accountNumber":   "1234567890123",
		"accountName":     "Test User",
		"bankCode":        "HBL",
		"customerIp":      "1.2.3.4",
		"notifyUrl":       config.NotifyUrl,
		"description":     "Test payout - bank transfer",
	})
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		fmt.Println("代付订单创建成功!")
		fmt.Printf("平台订单号: %v\n", data["orderId"])
		status := toInt(data["status"])
		statusText := statusMap[status]
		if statusText == "" {
			statusText = "未知"
		}
		fmt.Printf("订单状态:   %v (%s)\n", data["status"], statusText)
	} else {
		fmt.Printf("创建失败: %v (code: %v)\n", result["message"], result["result"])
	}
	fmt.Println()

	// ============================================================
	// 6. 查询订单状态
	// ============================================================
	fmt.Println("========== 6. 查询订单状态 ==========")
	result, err = client.QueryOrderStatus(depositOrderNo)
	if err != nil {
		fmt.Printf("异常: %v\n", err)
	} else if toInt(result["result"]) == 0 {
		data := result["data"].(map[string]interface{})
		status := toInt(data["status"])
		statusText := statusMap[status]
		if statusText == "" {
			statusText = "未知"
		}
		fmt.Printf("商户订单号: %v\n", data["merchantOrderNo"])
		fmt.Printf("平台订单号: %v\n", data["orderNo"])
		fmt.Printf("订单状态:   %v (%s)\n", data["status"], statusText)
		fmt.Printf("订单金额:   %v %v\n", data["amount"], data["currency"])
	} else {
		fmt.Printf("查询失败: %v (code: %v)\n", result["message"], result["result"])
	}
	fmt.Println()

	fmt.Println("========== 完成 ==========")
	fmt.Println("回调处理请参考 callback/ 目录")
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

// randomHex 生成指定字节数的随机十六进制字符串
func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
