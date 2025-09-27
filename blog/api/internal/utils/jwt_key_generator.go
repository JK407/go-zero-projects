package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"time"
)

// JWTKeyGenerator JWT密钥生成器
type JWTKeyGenerator struct{}

// GenerateRandomKey 生成随机字符串密钥
// length: 密钥长度（字节数），建议至少32字节
func (g *JWTKeyGenerator) GenerateRandomKey(length int) (string, error) {
	if length < 32 {
		return "", fmt.Errorf("密钥长度至少需要32字节")
	}
	
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成随机密钥失败: %v", err)
	}
	
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// GenerateHexKey 生成十六进制格式的密钥
func (g *JWTKeyGenerator) GenerateHexKey(length int) (string, error) {
	if length < 32 {
		return "", fmt.Errorf("密钥长度至少需要32字节")
	}
	
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成随机密钥失败: %v", err)
	}
	
	return hex.EncodeToString(bytes), nil
}

// GenerateComplexKey 生成复杂密钥（包含时间戳和随机数）
func (g *JWTKeyGenerator) GenerateComplexKey() (string, error) {
	// 生成32字节随机数
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("生成随机数失败: %v", err)
	}
	
	// 添加时间戳
	timestamp := time.Now().Unix()
	
	// 组合密钥
	key := fmt.Sprintf("%s_%d_%s", 
		base64.URLEncoding.EncodeToString(randomBytes),
		timestamp,
		generateRandomString(16))
	
	return key, nil
}

// GenerateRSAKeyPair 生成RSA密钥对（用于RS256算法）
func (g *JWTKeyGenerator) GenerateRSAKeyPair(bits int) (privateKey, publicKey string, err error) {
	if bits < 2048 {
		return "", "", fmt.Errorf("RSA密钥长度至少需要2048位")
	}
	
	// 生成私钥
	privKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return "", "", fmt.Errorf("生成RSA私钥失败: %v", err)
	}
	
	// 编码私钥
	privKeyBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		return "", "", fmt.Errorf("编码私钥失败: %v", err)
	}
	
	privKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privKeyBytes,
	})
	
	// 编码公钥
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		return "", "", fmt.Errorf("编码公钥失败: %v", err)
	}
	
	pubKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	})
	
	return string(privKeyPEM), string(pubKeyPEM), nil
}

// GenerateSecureRandomKey 生成高安全性密钥
func (g *JWTKeyGenerator) GenerateSecureRandomKey() (string, error) {
	// 使用加密安全的随机数生成器
	const keyLength = 64 // 512位密钥
	bytes := make([]byte, keyLength)
	
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成安全随机密钥失败: %v", err)
	}
	
	// 添加额外的随机性
	nonce, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("生成随机数失败: %v", err)
	}
	
	// 组合最终密钥
	finalKey := fmt.Sprintf("%s.%d.%d", 
		base64.URLEncoding.EncodeToString(bytes),
		time.Now().UnixNano(),
		nonce.Int64())
	
	return finalKey, nil
}

// generateRandomString 生成指定长度的随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[num.Int64()]
	}
	return string(b)
}

// ValidateKeyStrength 验证密钥强度
func (g *JWTKeyGenerator) ValidateKeyStrength(key string) (bool, string) {
	if len(key) < 32 {
		return false, "密钥长度不足，建议至少32个字符"
	}
	
	if len(key) < 64 {
		return true, "密钥强度中等，建议使用64个字符以上"
	}
	
	return true, "密钥强度良好"
}

// NewJWTKeyGenerator 创建JWT密钥生成器实例
func NewJWTKeyGenerator() *JWTKeyGenerator {
	return &JWTKeyGenerator{}
}