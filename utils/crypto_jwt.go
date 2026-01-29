package utils

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"strings"
)

// GenerateES256KeyPair 生成ES256算法所需的ECDSA密钥对
func GenerateES256KeyPair() (*ecdsa.PrivateKey, *ecdsa.PublicKey, error) {
	// 使用P-256曲线生成私钥
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("生成私钥失败: %w", err)
	}

	// 从私钥导出公钥
	publicKey := &privateKey.PublicKey

	return privateKey, publicKey, nil
}

// SavePrivateKeyToPEM 将私钥保存为PEM格式
func SavePrivateKeyToPEM(privateKey *ecdsa.PrivateKey, filename string) error {
	keyBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("序列化私钥失败: %w", err)
	}

	keyBlock := &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyBytes,
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	if err := pem.Encode(file, keyBlock); err != nil {
		return fmt.Errorf("写入PEM数据失败: %w", err)
	}

	return nil
}

// SavePublicKeyToPEM 将公钥保存为PEM格式
func SavePublicKeyToPEM(publicKey *ecdsa.PublicKey, filename string) error {
	keyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("序列化公钥失败: %w", err)
	}

	keyBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: keyBytes,
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	if err := pem.Encode(file, keyBlock); err != nil {
		return fmt.Errorf("写入PEM数据失败: %w", err)
	}

	return nil
}

func normalizeKeyString(keyStr string) string {
	return strings.ReplaceAll(keyStr, "\\n", "\n")
}

// StringToPrivateKey 将PEM格式字符串转换为私钥
func StringToPrivateKey(normalizedKey string) (*ecdsa.PrivateKey, error) {
	privateKeyStr := normalizeKeyString(normalizedKey)

	block, _ := pem.Decode([]byte(privateKeyStr))
	if block == nil {
		return nil, fmt.Errorf("无效的PEM格式")
	}

	if block.Type != "EC PRIVATE KEY" {
		return nil, fmt.Errorf("不是EC私钥PEM块")
	}

	privateKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析EC私钥失败: %w", err)
	}

	return privateKey, nil
}

// StringToPublicKey 将PEM格式字符串转换为公钥
func StringToPublicKey(normalizedKey string) (*ecdsa.PublicKey, error) {
	publicKeyStr := normalizeKeyString(normalizedKey)

	block, _ := pem.Decode([]byte(publicKeyStr))
	if block == nil {
		return nil, fmt.Errorf("无效的PEM格式")
	}

	if block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("不是公钥PEM块")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析公钥失败: %w", err)
	}

	publicKey, ok := pub.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("不是ECDSA公钥")
	}

	return publicKey, nil
}

func Generate() {
	// 1. 生成密钥对
	privateKey, publicKey, err := GenerateES256KeyPair()
	if err != nil {
		log.Fatalf("生成密钥对失败: %v", err)
	}

	// 保存密钥对到文件（可选）
	err = SavePrivateKeyToPEM(privateKey, "private_key.pem")
	if err != nil {
		log.Printf("保存私钥失败: %v", err)
	}

	err = SavePublicKeyToPEM(publicKey, "public_key.pem")
	if err != nil {
		log.Printf("保存公钥失败: %v", err)
	}

}
