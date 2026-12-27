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

package logic

import (
	"context"
	"net/http"
	"time"

	ws "beaver/app/ws/ws_api/internal/logic/websocket"
	ws_auth "beaver/app/ws/ws_api/internal/logic/websocket/auth"
	ws_conn "beaver/app/ws/ws_api/internal/logic/websocket/conn"
	"beaver/app/ws/ws_api/internal/logic/websocket/heartbeat"
	"beaver/app/ws/ws_api/internal/svc"
	"beaver/app/ws/ws_api/internal/types"
	"beaver/core/coreonline"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"

	"github.com/gorilla/websocket"
)

type ChatWebsocketLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewChatWebsocketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatWebsocketLogic {
	return &ChatWebsocketLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("chat_websocket", ctx),
	}
}
func (l *ChatWebsocketLogic) ChatWebsocket(req *types.WsReq, w http.ResponseWriter, r *http.Request) (resp *types.WsRes, err error) {
	trustedUserID, id, authErr := ws_auth.VerifyNorthboundWs(r, req.UserID)
	preciseType := id.DeviceOS
	deviceGroup := id.Slot
	if authErr != nil {
		l.logger.Error(model.LogMsg{
			Text: "WS鉴权失败",
			Data: map[string]any{"queryUserId": req.UserID, "preciseType": preciseType, "deviceGroup": deviceGroup, "err": authErr.Error()},
		})
		http.Error(w, authErr.Error(), http.StatusUnauthorized)
		return nil, nil
	}

	l.ctx = beaverlog.Attach(l.ctx, r, trustedUserID, map[string]any{
		"device_id":          id.DeviceID,
		"client_remote_addr": r.RemoteAddr,
		"user_agent":         r.Header.Get("User-Agent"),
	})
	l.logger = beaverlog.New("chat_websocket", l.ctx)

	conn, err := upgradeToWebSocket(w, r)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "WebSocket升级失败",
			Data: map[string]any{"userId": trustedUserID, "err": err.Error()},
		})
		return nil, nil
	}

	configureWebSocketConn(conn, l.svcCtx)

	client := ws_conn.NewClient(conn)

	userKey := ws_conn.GetUserKey(trustedUserID, deviceGroup)

	l.logger.Info(model.LogMsg{
		Text: "用户上线",
		Data: map[string]interface{}{
			"userId":      trustedUserID,
			"deviceGroup": deviceGroup,
			"preciseType": preciseType,
			"remoteAddr":  conn.RemoteAddr().String(),
		},
	})
	l.manageUserConnection(userKey, client, trustedUserID, deviceGroup)
	coreonline.MarkOnline(l.svcCtx.Redis, trustedUserID, deviceGroup, l.svcCtx.InstanceID)
	connAddr := conn.RemoteAddr().String()
	defer func() {
		conn.Close()
		l.cleanupConnection(trustedUserID, deviceGroup, connAddr)
	}()

	heartbeatManager := heartbeat.NewManager(client, trustedUserID, deviceGroup, l.svcCtx)
	defer heartbeatManager.Stop()
	heartbeatManager.Start()

	req.UserID = trustedUserID
	ws.HandleWebSocketMessages(l.ctx, l.svcCtx, req, deviceGroup, r, client)

	return nil, nil
}

func (l *ChatWebsocketLogic) manageUserConnection(userKey string, client *ws_conn.Client, userID, deviceGroup string) {
	ws_conn.WsMapMutex.Lock()
	defer ws_conn.WsMapMutex.Unlock()

	addr := client.Conn.RemoteAddr().String()
	userWsInfo, ok := ws_conn.UserOnlineWsMap[userKey]

	if ok {
		if device.IsKickSlot(deviceGroup) {
			for oldAddr, oldClient := range userWsInfo.WsClientMap {
				l.logger.Info(model.LogMsg{
					Text: "槽位互踢关闭旧连接",
					Data: map[string]interface{}{"userId": userID, "deviceGroup": deviceGroup, "oldAddr": oldAddr},
				})
				oldClient.Conn.Close()
				delete(userWsInfo.WsClientMap, oldAddr)
			}
		}
		userWsInfo.WsClientMap[addr] = client
	} else {
		ws_conn.UserOnlineWsMap[userKey] = &ws_conn.UserWsInfo{
			WsClientMap: map[string]*ws_conn.Client{addr: client},
		}
	}

	l.logger.Info(model.LogMsg{
		Text: "连接注册成功",
		Data: map[string]interface{}{"userId": userID, "deviceGroup": deviceGroup},
	})
}

func configureWebSocketConn(conn *websocket.Conn, svcCtx *svc.ServiceContext) {
	conn.SetReadLimit(int64(svcCtx.Config.WebSocket.MaxMessageSize))
	pongWait := time.Duration(svcCtx.Config.WebSocket.PongWait) * time.Second
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
}

func upgradeToWebSocket(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	upGrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	return upGrader.Upgrade(w, r, nil)
}

func (l *ChatWebsocketLogic) cleanupConnection(userID, deviceGroup, addr string) {
	ws_conn.WsMapMutex.Lock()
	defer ws_conn.WsMapMutex.Unlock()

	userKey := ws_conn.GetUserKey(userID, deviceGroup)
	userWsInfo, ok := ws_conn.UserOnlineWsMap[userKey]
	if !ok {
		coreonline.MarkOffline(l.svcCtx.Redis, userID, deviceGroup, l.svcCtx.InstanceID)
		return
	}

	delete(userWsInfo.WsClientMap, addr)
	if len(userWsInfo.WsClientMap) == 0 {
		delete(ws_conn.UserOnlineWsMap, userKey)
		coreonline.MarkOffline(l.svcCtx.Redis, userID, deviceGroup, l.svcCtx.InstanceID)
		l.logger.Info(model.LogMsg{
			Text: "用户下线",
			Data: map[string]interface{}{"userId": userID, "deviceGroup": deviceGroup},
		})
	}
}