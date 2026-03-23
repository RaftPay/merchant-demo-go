package raftpay

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
)

// EncryptWithPrivateKey 使用商户私钥加密数据（商户 → 平台）
//
// 算法: RSA/ECB/PKCS1Padding（Type 1），分段加密
// Go 标准库不直接提供"私钥加密"，这里手动实现:
// PKCS1 v1.5 Type 1 填充 + 模幂运算（d, N）
func EncryptWithPrivateKey(plainText string, privateKeyBase64 string) (string, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(cleanKey(privateKeyBase64))
	if err != nil {
		return "", fmt.Errorf("私钥 Base64 解码失败: %w", err)
	}

	parsed, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		return "", fmt.Errorf("私钥解析失败: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("密钥类型不是 RSA")
	}

	keySize := rsaKey.Size() // 2048位 = 256字节
	maxBlock := keySize - 11 // PKCS1Padding 占 11 字节

	data := []byte(plainText)
	var result []byte

	for offset := 0; offset < len(data); {
		blockLen := maxBlock
		if offset+blockLen > len(data) {
			blockLen = len(data) - offset
		}
		block := data[offset : offset+blockLen]

		// PKCS1 v1.5 Type 1 填充 + 私钥模幂运算
		padded := pkcs1v15Pad(block, keySize)
		c := new(big.Int).SetBytes(padded)
		m := new(big.Int).Exp(c, rsaKey.D, rsaKey.N)
		encrypted := make([]byte, keySize)
		mBytes := m.Bytes()
		copy(encrypted[keySize-len(mBytes):], mBytes)

		result = append(result, encrypted...)
		offset += blockLen
	}

	return base64.StdEncoding.EncodeToString(result), nil
}

// DecryptWithPublicKey 使用平台公钥解密数据（平台 → 商户，用于回调解密）
//
// 分段解密，每段 keySize 字节，去除 PKCS1 Type 1 填充
func DecryptWithPublicKey(encryptedBase64 string, publicKeyBase64 string) (string, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(cleanKey(publicKeyBase64))
	if err != nil {
		return "", fmt.Errorf("公钥 Base64 解码失败: %w", err)
	}

	pubKeyInterface, err := x509.ParsePKIXPublicKey(keyBytes)
	if err != nil {
		return "", fmt.Errorf("公钥解析失败: %w", err)
	}
	rsaKey, ok := pubKeyInterface.(*rsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("密钥类型不是 RSA")
	}

	keySize := rsaKey.Size()
	data, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("密文 Base64 解码失败: %w", err)
	}

	var result []byte

	for offset := 0; offset < len(data); {
		blockLen := keySize
		if offset+blockLen > len(data) {
			blockLen = len(data) - offset
		}
		block := data[offset : offset+blockLen]

		// 公钥模幂运算
		c := new(big.Int).SetBytes(block)
		m := new(big.Int).Exp(c, big.NewInt(int64(rsaKey.E)), rsaKey.N)
		decrypted := make([]byte, keySize)
		mBytes := m.Bytes()
		copy(decrypted[keySize-len(mBytes):], mBytes)

		// 去除 PKCS1 Type 1 填充: 0x00 0x01 0xFF...0xFF 0x00 <data>
		idx := 2
		for idx < len(decrypted) && decrypted[idx] != 0x00 {
			idx++
		}
		if idx >= len(decrypted) {
			return "", fmt.Errorf("PKCS1 填充格式错误")
		}
		result = append(result, decrypted[idx+1:]...)

		offset += blockLen
	}

	return string(result), nil
}

// pkcs1v15Pad 执行 PKCS1 v1.5 Type 1 填充（用于私钥加密）
//
//	格式: 0x00 0x01 [0xFF padding] 0x00 [data]
func pkcs1v15Pad(data []byte, keySize int) []byte {
	paddingLen := keySize - len(data) - 3
	padded := make([]byte, keySize)
	padded[0] = 0x00
	padded[1] = 0x01
	for i := 0; i < paddingLen; i++ {
		padded[2+i] = 0xFF
	}
	padded[2+paddingLen] = 0x00
	copy(padded[3+paddingLen:], data)
	return padded
}

// cleanKey 清理密钥字符串，移除 PEM 头尾和空白字符
func cleanKey(key string) string {
	var result string
	for _, line := range strings.Split(key, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "-----") {
			continue
		}
		result += strings.TrimSpace(line)
	}
	return result
}
