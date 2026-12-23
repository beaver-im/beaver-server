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

package core

import (
	"beaver/app/gateway/gateway_api/types"
	"beaver/commonconfig"
	"beaver/common/etcd"
	"beaver/common/traceid"
	authcli "beaver/remote/auth"
	"beaver/utils/assertion"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"
	"beaver/utils/jwts"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// apiGwLogger 网关 API 代理包级日志器（用于无 ctx 的辅助函数）
var apiGwLogger = beaverlog.New("gateway_api_proxy")

type BaseResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func writeErrorResponse(res http.ResponseWriter, msg string, statusCode int, uuid string) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(statusCode)
	response := BaseResponse{Code: 1, Msg: msg}
	byteData, _ := json.Marshal(response)
	res.Write(byteData)
	apiGwLogger.Info(model.LogMsg{Text: "响应输出", Data: map[string]interface{}{"uuid": uuid, "body": string(byteData)}})

}

// Proxy 做外部票验签 + 身份头规范化 + 网关断言注入 + 服务发现反向代理。
// 业务用 JWKS 验网关公钥（北向）或本团队 S2S（东西向）；身份由断言载荷重建。
type Proxy struct {
	Config         types.Config
	auth           authMatcher   // 预编译的公开/鉴权正则，NewProxy 装配
	signer         *assertion.Signer
	ticketVerifier *jwts.Verifier // auth_api 的 JWKS 公钥验外部票
	sessions       *sessionCache // 会话校验结果本地缓存（3s TTL）
}

// NewProxy 用配置构造代理，预编译鉴权正则并装配断言签发器；任一失败即返回错误，调用方须 fail-fast。
func NewProxy(config types.Config) (*Proxy, error) {
	matcher, err := compileAuthMatcher(config)
	if err != nil {
		return nil, err
	}
	if len(config.PublicPatterns) == 0 {
		apiGwLogger.Error(model.LogMsg{Text: "gateway.yaml 未配置 PublicPatterns，登录等公开端点会被要求带票"})
	}
	a := config.Assertion
	signer, err := assertion.NewSigner(
		a.KeyID,
		a.Issuer,
		a.ClientID,
		time.Duration(a.TTLSeconds)*time.Second,
		a.PrivateKeyPEM,
		a.PrivateKeyFile,
	)
	if err != nil {
		return nil, fmt.Errorf("网关断言签发器: %w", err)
	}
	tv := config.TicketVerify
	ticketVerifier, err := jwts.NewVerifier(tv.Issuer, tv.JWKS, tv.JWKSFile, tv.JWKSURL, time.Duration(tv.RefreshSec)*time.Second)
	if err != nil {
		return nil, fmt.Errorf("外部票公钥: %w", err)
	}
	// 装配鉴权中心出站客户端：验签后每请求强制查会话（sid 失效即 401，本地 3s 缓存挡重复查询）。
	commonconfig.Load(config.RemoteProxy)
	authcli.Init(config.Name, config.RemoteProxy.Auth.ClientSecret)
	return &Proxy{Config: config, auth: matcher, signer: signer, ticketVerifier: ticketVerifier, sessions: newSessionCache()}, nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	_, _ = r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Hijack 透传到底层 Writer，否则 ReverseProxy 无法升级 WebSocket（会回 502）。
func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("response writer does not support hijacking")
	}
	return hj.Hijack()
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func isWebSocketRequest(req *http.Request) bool {
	return strings.EqualFold(req.Header.Get("Upgrade"), "websocket")
}

func bodyForLog(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	const maxLogBody = 8 << 10 // 8KB，避免大文件/大包打爆日志
	truncated := false
	if len(raw) > maxLogBody {
		raw = raw[:maxLogBody]
		truncated = true
	}
	var obj any
	if err := json.Unmarshal(raw, &obj); err == nil {
		if truncated {
			return map[string]any{"data": obj, "truncated": true}
		}
		return obj
	}
	s := string(raw)
	if truncated {
		return s + "...(truncated)"
	}
	return s
}

func (p Proxy) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	// 签发方 JWKS 公开端点（OIDC 同款）；不鉴权。业务也可静态挂同一份 JWKS。
	if req.URL.Path == "/.well-known/jwks.json" && (req.Method == http.MethodGet || req.Method == http.MethodHead) {
		raw, err := p.signer.JWKS()
		if err != nil {
			http.Error(res, "jwks unavailable", http.StatusInternalServerError)
			return
		}
		res.Header().Set("Content-Type", "application/json")
		res.Header().Set("Cache-Control", "public, max-age=60")
		res.WriteHeader(http.StatusOK)
		if req.Method == http.MethodGet {
			_, _ = res.Write(raw)
		}
		return
	}

	start := time.Now()
	clientUuid := traceid.ClientUuidFromHeaders(req.Header)
	serverTrace := ensureServerTraceId(res, req)
	ctx := traceid.WithContext(req.Context(), serverTrace, clientUuid)

	lg := beaverlog.New("proxy", ctx)
	rec := &statusRecorder{ResponseWriter: res, status: http.StatusOK}
	clientIP := getClientIP(req)
	method := req.Method
	path := req.URL.Path

	var reqBody []byte
	if req.Body != nil {
		reqBody, _ = io.ReadAll(req.Body)
		_ = req.Body.Close()
		req.Body = io.NopCloser(bytes.NewReader(reqBody))
		req.ContentLength = int64(len(reqBody))
	}

	finish := func(text string, level string, extra map[string]any) {
		data := map[string]any{
			"method":   method,
			"path":     path,
			"clientIp": clientIP,
			"status":   rec.status,
			"duration": time.Since(start).String(),
			"req":      bodyForLog(reqBody),
			"resp":     bodyForLog(rec.body.Bytes()),
		}
		if q := req.URL.RawQuery; q != "" {
			data["query"] = q
		}
		for k, v := range extra {
			data[k] = v
		}
		msg := model.LogMsg{Text: text, Data: data}
		switch level {
		case "warn":
			lg.Warn(msg)
		case "error":
			lg.Error(msg)
		default:
			lg.Info(msg)
		}
	}

	// 限流检查
	if p.Config.Limit.Enable {
		if !p.rateLimitCheck(clientIP) {
			writeErrorResponse(rec, "请求频率过高", http.StatusTooManyRequests, serverTrace)
			finish("请求频率过高", "warn", nil)
			return
		}
	}

	// 鉴权流水线：剥客户端身份头 → 外部票按路由组验 → 写身份头 → 注入网关 ES256 断言。
	// 鉴权失败直接 401，不进入服务发现与转发。东西向不经网关。
	kind, userClaims, err := p.authenticate(req)
	if err != nil {
		writeAuthError(rec, err.Error())
		finish("网关鉴权失败", "warn", map[string]any{"reason": err.Error()})
		return
	}
	if err := p.enforceBeaverClient(req, kind, userClaims); err != nil {
		writeAuthError(rec, err.Error())
		finish("网关终端校验失败", "warn", map[string]any{"reason": err.Error()})
		return
	}
	// 会话强制校验：验签后再查鉴权中心，sid 失效即 401（重新登录/登出/踢设备当场生效）。
	// 校验通过时带回会话槽位，写 Beaver-Slot 转发头（下游 WS 等凭它定位设备，无槽位不写）。
	slot, err := p.verifySession(ctx, kind, userClaims, device.ReadDeviceID(req))
	if err != nil {
		writeAuthError(rec, err.Error())
		finish("会话校验失败", "warn", map[string]any{"reason": err.Error()})
		return
	}
	if slot != "" {
		req.Header.Set(HeaderSlot, slot)
	}
	if err := p.injectGatewayAssertion(req, kind); err != nil {
		writeErrorResponse(rec, "身份断言注入失败", http.StatusInternalServerError, serverTrace)
		finish("身份断言注入失败", "error", map[string]any{"reason": err.Error()})
		return
	}

	// 匹配路由：标准路径为 /{team}/{surface}/{service}/{group}/v1/{action}，
	// 取第 3 段 service；surface 只接受 api / admin。
	regex := regexp.MustCompile(`^/[^/]+/(?:api|admin)/([^/]+)/`)

	addrList := regex.FindStringSubmatch(req.URL.Path)
	if len(addrList) != 2 {
		writeErrorResponse(rec, "请求不匹配", http.StatusBadRequest, serverTrace)
		finish("请求不匹配", "warn", nil)
		return
	}

	service := addrList[1]
	// 服务映射：service 段 → 完整 etcd 服务名（如 user→account_api），未命中默认 {service}_api。
	if mapped, ok := p.Config.ServiceAlias[service]; ok {
		service = mapped
	} else {
		service = commonconfig.HTTPDiscoveryName(service)
	}
	// 增加重试机制
	var addr string
	for i := 0; i < 3; i++ {
		addr = etcd.GetServiceAddr(p.Config.Etcd.Addrs(), p.Config.Etcd.User, p.Config.Etcd.Pass, service)
		if addr != "" {
			break
		}
		lg.Error(model.LogMsg{Text: "获取服务地址失败", Data: map[string]interface{}{"attempt": i + 1, "service": service}})
		time.Sleep(100 * time.Millisecond)
	}

	if addr == "" {
		writeErrorResponse(rec, "服务暂时不可用", http.StatusServiceUnavailable, serverTrace)
		finish("服务不可用", "error", map[string]any{"service": service})
		lg.Error(model.LogMsg{Text: "未匹配到服务", Data: map[string]interface{}{"service": service}})
		return
	}

	remote, _ := url.Parse(fmt.Sprintf("http://%s", addr))
	reverseProxy := httputil.NewSingleHostReverseProxy(remote)

	// 修改默认的 Director 函数以保留 User-Agent
	originalDirector := reverseProxy.Director
	reverseProxy.Director = func(req *http.Request) {
		originalDirector(req)
		if userAgent := req.Header.Get("User-Agent"); userAgent != "" {
			req.Header.Set("User-Agent", userAgent)
		}
		if clientIP := getClientIP(req); clientIP != "" {
			req.Header.Set("ClientIp", clientIP)
		}
		// 只透传服务端 X-Request-Id；客户端 Uuid 原样保留，互不覆盖
		if id := req.Header.Get(traceid.HeaderRequestID); id != "" {
			req.Header.Set(traceid.HeaderRequestID, id)
		}
	}

	// WebSocket 必须走原始 ResponseWriter：避免缓冲响应体，并保证 Hijack 可用
	out := http.ResponseWriter(rec)
	if isWebSocketRequest(req) {
		out = res
	}
	reverseProxy.ServeHTTP(out, req)
	if isWebSocketRequest(req) && rec.status == http.StatusOK {
		rec.status = http.StatusSwitchingProtocols
	}
	finish("网关请求完成", "info", map[string]any{"service": service})
}

// ensureServerTraceId Gateway 入口始终生成服务端 trace，与客户端 Uuid 无关。
func ensureServerTraceId(res http.ResponseWriter, req *http.Request) string {
	id := traceid.New()
	traceid.AttachServerTrace(res, req, id)
	return id
}

// getClientIP 获取客户端真实IP
func getClientIP(req *http.Request) string {
	// 优先从 X-Forwarded-For 获取
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// 其次从 X-Real-IP 获取
	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// 最后从 RemoteAddr 获取
	return req.RemoteAddr
}

// rateLimitCheck 限流检查
var globalRateLimiter *RateLimiter

func (p Proxy) rateLimitCheck(clientIP string) bool {
	if globalRateLimiter == nil {
		globalRateLimiter = NewRateLimiter(p.Config.Limit.Rate, p.Config.Limit.Burst)
	}
	return globalRateLimiter.Allow(clientIP)
}
