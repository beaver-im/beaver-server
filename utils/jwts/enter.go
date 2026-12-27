/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

// Package jwts 外部票（用户/开发者/管理员/上传能力票）的 ES256 签发与 JWKS 验签。
//
// 签发私钥只在 auth_api；网关与业务服务从 auth 的 JWKS 端点拉取公钥并按 kid 验票，
// 支持多 kid 共存轮换。JWT 原文不落服务端，撤销靠票内 sid 在 auth 会话 Redis 中是否存在。
package jwts

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"beaver/utils/assertion"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	jwtlib "github.com/golang-jwt/jwt/v4"
)

const (
	AudienceUser      = "beaver:user"
	AudienceDeveloper = "beaver:developer"
	AudienceAdmin     = "beaver:admin"
	AudienceUpload    = "beaver:upload"
	DefaultIssuer     = "beaver-auth"
	clockSkew         = 30 * time.Second
	// DefaultJWKSRefresh JWKS 默认刷新间隔；auth 侧轮换时新旧 kid 同时在线，
	// 依赖方在刷新间隔内自动获得新公钥，无需重启与改配置。
	DefaultJWKSRefresh = 60 * time.Second
	jwksFetchTimeout   = 3 * time.Second
	// jwksStartupWait 启动期同步拉取 JWKS 的总等待时长：多个服务同时启动时 auth_api 可能
	// 晚几秒就绪，等待窗口内退避重试；超时仍失败则构造失败、服务启动失败，不带病接流量。
	jwksStartupWait = 30 * time.Second
)

type JwtPayLoad struct {
	NickName string `json:"nickName"`
	UserID   string `json:"userId"`
	DeviceID string `json:"deviceId"`
	SID      string `json:"sid"`
}

type CustomClaims struct {
	JwtPayLoad
	jwtlib.RegisteredClaims
}

// NewSID 生成会话 ID（16 字节随机 hex）。由 auth 签票时生成并同时落会话。
func NewSID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type jwksDoc struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

// RotatingKey 轮换窗口内仍有效的旧公钥（只验证，不签发）。
type RotatingKey struct {
	KeyID          string
	PrivateKeyPEM  string
	PrivateKeyFile string
}

// Signer 外部票签发器：ES256 + kid，私钥只在 auth_api。
// rotating 里的旧 key 只导出到 JWKS，保证轮换期间旧票仍可验，直到旧票全过期后移除。
type Signer struct {
	key      *ecdsa.PrivateKey
	keyID    string
	issuer   string
	rotating map[string]*ecdsa.PublicKey
}

func NewSigner(keyID, issuer, privateKeyPEM, privateKeyFile string, rotating []RotatingKey) (*Signer, error) {
	key, err := parsePrivateKey(privateKeyPEM, privateKeyFile)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(keyID) == "" {
		return nil, errors.New("外部票 KeyID 不能为空")
	}
	if issuer == "" {
		issuer = DefaultIssuer
	}
	rot := make(map[string]*ecdsa.PublicKey, len(rotating))
	for _, rk := range rotating {
		if strings.TrimSpace(rk.KeyID) == "" {
			return nil, errors.New("轮换公钥缺少 KeyID")
		}
		if rk.KeyID == keyID {
			return nil, errors.New("轮换公钥 KeyID 与当前签发 KeyID 重复")
		}
		k, err := parsePrivateKey(rk.PrivateKeyPEM, rk.PrivateKeyFile)
		if err != nil {
			return nil, fmt.Errorf("轮换公钥 %s: %w", rk.KeyID, err)
		}
		rot[rk.KeyID] = &k.PublicKey
	}
	return &Signer{key: key, keyID: keyID, issuer: issuer, rotating: rot}, nil
}

func parsePrivateKey(privateKeyPEM, privateKeyFile string) (*ecdsa.PrivateKey, error) {
	pemBytes := strings.TrimSpace(privateKeyPEM)
	if path := strings.TrimSpace(privateKeyFile); path != "" {
		b, err := os.ReadFile(path)
		if err == nil {
			pemBytes = string(b)
		} else if pemBytes == "" {
			return nil, fmt.Errorf("读取外部票私钥文件: %w", err)
		}
	}
	if pemBytes == "" {
		return nil, errors.New("外部票私钥未配置")
	}
	// assertion 包提供 PEM 解析（EC P-256），仅复用解析逻辑，不共享任何密钥材料。
	key, err := assertion.ParsePrivateKeyPEM(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("外部票私钥: %w", err)
	}
	if key.Curve != elliptic.P256() {
		return nil, errors.New("外部票私钥必须使用 P-256 曲线")
	}
	return key, nil
}

// Sign 签发指定受众与有效期的外部票。
func (s *Signer) Sign(payload JwtPayLoad, audience string, ttl time.Duration) (string, error) {
	if s == nil || s.key == nil {
		return "", errors.New("外部票签发器未配置")
	}
	if payload.UserID == "" || audience == "" || ttl <= 0 {
		return "", errors.New("外部票签发参数不完整")
	}
	now := time.Now()
	jti := make([]byte, 16)
	_, _ = rand.Read(jti)
	claims := CustomClaims{
		JwtPayLoad: payload,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   payload.UserID,
			Audience:  jwtlib.ClaimStrings{audience},
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
			NotBefore: jwtlib.NewNumericDate(now.Add(-clockSkew)),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ID:        base64.RawURLEncoding.EncodeToString(jti),
		},
	}
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodES256, claims)
	token.Header["kid"] = s.keyID
	return token.SignedString(s.key)
}

// JWKS 导出当前签发公钥与轮换窗口内旧公钥的 RFC 7517 文档。
func (s *Signer) JWKS() ([]byte, error) {
	if s == nil || s.key == nil {
		return nil, errors.New("外部票签发器未配置")
	}
	keys := []jwkKey{publicJWK(s.keyID, &s.key.PublicKey)}
	for kid, pub := range s.rotating {
		keys = append(keys, publicJWK(kid, pub))
	}
	return json.Marshal(jwksDoc{Keys: keys})
}

func publicJWK(kid string, pub *ecdsa.PublicKey) jwkKey {
	return jwkKey{
		Kty: "EC",
		Crv: "P-256",
		Alg: "ES256",
		Use: "sig",
		Kid: kid,
		X:   base64.RawURLEncoding.EncodeToString(pub.X.FillBytes(make([]byte, 32))),
		Y:   base64.RawURLEncoding.EncodeToString(pub.Y.FillBytes(make([]byte, 32))),
	}
}

// Verifier 按 kid 从 auth 的 JWKS 选公钥验外部票，支持后台定时刷新多 kid 密钥集。
type Verifier struct {
	mu     sync.RWMutex
	keys   map[string]*ecdsa.PublicKey
	issuer string

	jwksURL string
	refresh time.Duration
}

// NewVerifier 构造验签器。二选一：
//   - jwksURL 非空：启动期同步拉取 auth 的 JWKS，成功后才返回，保证服务开始接收请求时公钥已就绪；
//     等待窗口内 auth 尚未就绪会退避重试，超时返回错误由调用方中止启动；之后后台按周期刷新；
//   - 否则用静态 jwksJSON / jwksFile（仅用于离线工具）。
func NewVerifier(issuer, jwksJSON, jwksFile, jwksURL string, refresh time.Duration) (*Verifier, error) {
	if issuer == "" {
		issuer = DefaultIssuer
	}
	v := &Verifier{issuer: issuer, keys: map[string]*ecdsa.PublicKey{}}
	if url := strings.TrimSpace(jwksURL); url != "" {
		if refresh <= 0 {
			refresh = DefaultJWKSRefresh
		}
		v.jwksURL = url
		v.refresh = refresh
		if err := v.waitReady(); err != nil {
			return nil, err
		}
		go v.refreshLoop()
		return v, nil
	}
	raw := strings.TrimSpace(jwksJSON)
	if path := strings.TrimSpace(jwksFile); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取外部票 JWKS 文件: %w", err)
		}
		raw = string(b)
	}
	if err := v.Refresh(raw); err != nil {
		return nil, err
	}
	return v, nil
}

// Refresh 用 JWKS 文档原子替换当前公钥集；解析失败时保留原有公钥集。
func (v *Verifier) Refresh(raw string) error {
	keys, err := parseJWKS(raw)
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.keys = keys
	v.mu.Unlock()
	return nil
}

func parseJWKS(raw string) (map[string]*ecdsa.PublicKey, error) {
	var doc jwksDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("外部票 JWKS 非法: %w", err)
	}
	if len(doc.Keys) == 0 {
		return nil, errors.New("外部票 JWKS 不含任何密钥")
	}
	keys := make(map[string]*ecdsa.PublicKey, len(doc.Keys))
	for i, k := range doc.Keys {
		if !strings.EqualFold(k.Kty, "EC") || k.Crv != "P-256" || (k.Alg != "" && k.Alg != "ES256") {
			return nil, fmt.Errorf("外部票 JWKS[%d] 仅支持 EC P-256 / ES256", i)
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, fmt.Errorf("外部票 JWKS[%d] x: %w", i, err)
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, fmt.Errorf("外部票 JWKS[%d] y: %w", i, err)
		}
		x := new(big.Int).SetBytes(xBytes)
		y := new(big.Int).SetBytes(yBytes)
		if !elliptic.P256().IsOnCurve(x, y) {
			return nil, fmt.Errorf("外部票 JWKS[%d] 点不在 P-256 曲线上", i)
		}
		if k.Kid == "" {
			return nil, fmt.Errorf("外部票 JWKS[%d] 缺少 kid", i)
		}
		keys[k.Kid] = &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	}
	return keys, nil
}

func fetchJWKS(url string) ([]byte, error) {
	client := &http.Client{Timeout: jwksFetchTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS 端点返回 %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<10))
}

// pullOnce 拉取并热更新 JWKS。
func (v *Verifier) pullOnce() error {
	raw, err := fetchJWKS(v.jwksURL)
	if err != nil {
		return err
	}
	return v.Refresh(string(raw))
}

// waitReady 启动期同步拉取 JWKS：等待窗口内退避重试，成功后公钥集必然非空才返回。
func (v *Verifier) waitReady() error {
	deadline := time.Now().Add(jwksStartupWait)
	backoff := 200 * time.Millisecond
	for {
		err := v.pullOnce()
		if err == nil {
			return nil
		}
		if time.Now().Add(backoff).After(deadline) {
			return fmt.Errorf("启动期拉取外部票 JWKS 失败（%s）: %w", v.jwksURL, err)
		}
		beaverlog.New("JWKS").Error(model.LogMsg{Text: "启动期拉取外部票公钥失败，稍后重试", Data: map[string]any{
			"url": v.jwksURL, "err": err.Error(), "retryIn": backoff.String(),
		}})
		time.Sleep(backoff)
		if backoff *= 2; backoff > 2*time.Second {
			backoff = 2 * time.Second
		}
	}
}

// refreshLoop 定时刷新 JWKS 以跟进 auth 侧密钥轮换（轮换窗口内新旧 kid 同时在线）；
// 刷新失败保留当前公钥集并记日志，下一周期继续。
func (v *Verifier) refreshLoop() {
	ticker := time.NewTicker(v.refresh)
	defer ticker.Stop()
	for range ticker.C {
		if err := v.pullOnce(); err != nil {
			beaverlog.New("JWKS").Error(model.LogMsg{Text: "刷新外部票公钥失败", Data: map[string]any{
				"url": v.jwksURL, "err": err.Error(),
			}})
		}
	}
}

// Verify 按 kid 选公钥，固定 ES256 算法，校验 iss/aud/exp 与身份主体。
// 公钥已在启动期同步就绪，验票路径不做网络 IO。
func (v *Verifier) Verify(aud, raw string) (*CustomClaims, error) {
	if v == nil {
		return nil, errors.New("外部票验签器未配置")
	}
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("缺少认证令牌")
	}
	return v.verifyClaims(aud, raw)
}

func (v *Verifier) verifyClaims(aud, raw string) (*CustomClaims, error) {
	v.mu.RLock()
	keys := v.keys
	issuer := v.issuer
	v.mu.RUnlock()
	if len(keys) == 0 {
		return nil, errors.New("外部票公钥未就绪")
	}
	parsed, err := jwtlib.ParseWithClaims(raw, &CustomClaims{}, func(t *jwtlib.Token) (interface{}, error) {
		if t.Method.Alg() != "ES256" {
			return nil, fmt.Errorf("非预期签名算法: %v", t.Header["alg"])
		}
		kid, _ := t.Header["kid"].(string)
		key, ok := keys[kid]
		if !ok {
			return nil, fmt.Errorf("未知的外部票 kid: %q", kid)
		}
		return key, nil
	})
	if err != nil {
		return nil, err
	}
	c, ok := parsed.Claims.(*CustomClaims)
	if !ok || !parsed.Valid {
		return nil, errors.New("无效的外部票")
	}
	if c.Issuer != issuer {
		return nil, errors.New("外部票签发方不匹配")
	}
	if !c.VerifyAudience(aud, true) {
		return nil, errors.New("票据与访问平面不匹配")
	}
	if c.UserID == "" {
		return nil, errors.New("外部票缺少身份主体")
	}
	// 上传能力票不建会话，其余三类登录票必须带 sid（网关据此查会话）。
	if aud != AudienceUpload && c.SID == "" {
		return nil, errors.New("外部票缺少会话标识")
	}
	return c, nil
}
