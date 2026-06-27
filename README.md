# RaftPay Go 商户接入 Demo

Go 1.16+ 兼容，零第三方依赖，仅使用标准库。

## 快速开始

```bash
# 1. 复制配置文件并填入真实凭证
cp config.example.json config.json

# 2. 运行示例（调用全部接口）
go run ./example

# 3. 启动回调服务
go run ./callback
```

## 文件说明

| 文件/目录 | 说明 |
|-----------|------|
| `config.example.json` | 配置模板，复制为 `config.json` 使用 |
| `raftpay/crypto.go` | RSA 加解密工具，可直接复制到你的项目 |
| `raftpay/client.go` | API 客户端，封装了 4 个接口调用 |
| `raftpay/config.go` | 配置加载工具 |
| `example/main.go` | 全部接口调用示例 |
| `callback/main.go` | 回调通知接收端，部署到可被外网访问的地址 |

## 接口清单

| # | 接口 | 方法 |
|---|------|------|
| 1 | 代收订单创建（推荐直连） | `client.CreateDeposit(params)` + `directMode=1` |
| 2 | 代收订单创建（收银台模式，可选） | `client.CreateDeposit(params)` + `directMode=0` |
| 3 | 代付订单创建 | `client.CreatePayout(params)` |
| 4 | 订单状态查询 | `client.QueryOrderStatus(merchantOrderNo)` |
| 5 | 余额查询 | `client.QueryBalance()` |
| 6 | 回调通知处理 | 部署 `callback/main.go` |

## 集成到你的项目

只需复制 `raftpay/` 目录即可。

```go
import "github.com/RaftPay/merchant-demo-go/raftpay"

client := raftpay.NewRaftPayClient("商户ID", "商户私钥Base64", "https://api_server.raftpay")

// 创建代收
result, err := client.CreateDeposit(map[string]interface{}{
    "merchantOrderNo": "YOUR_ORDER_NO",
    "amount":          "100",
    "currency":        "PKR",
    "payType":         "JAZZCASH",
    "payerMobile":     "03001234567",
    "notifyUrl":       "https://your-domain.com/callback",
    "directMode":      1,
})

// 查询余额
result, err := client.QueryBalance()
```

## 回调配置

启动 `go run ./callback`，确保外网可访问，并在创建订单时传入该 URL 作为 `notifyUrl`。

回调重试机制：如未返回 `success`，平台将按 30s、1m、4m、10m、30m、1h、2h、6h、15h、24h 间隔重试，共 10 次。
