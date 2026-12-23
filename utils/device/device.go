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

package device

// 客户端形态（互踢槽位）：与北向头 deviceMode 一致
const (
	ModeApp      = "app"      // 原生壳（Flutter、uni app-plus 等）
	ModeDesktop  = "desktop"  // 桌面客户端（Electron）
	ModeWeb      = "web"      // 浏览器 H5
	ModeMiniApp  = "miniapp"  // 小程序（微信/支付宝/鸿蒙 MP 等，与原生 app 分槽）
)

// 宿主操作系统（设备档案）：与北向头 deviceOs 一致
const (
	DeviceIOS       = "ios"
	DeviceAndroid   = "android"
	DeviceWindows   = "windows"
	DeviceMacOS     = "macos"
	DeviceLinux     = "linux"
	DeviceHarmonyOS = "harmonyos"
	DeviceUnknown   = "illegal"
)

var kickSlots = []string{ModeApp, ModeDesktop, ModeWeb, ModeMiniApp}

// KickSlots 全部互踢槽位（app / desktop / web / miniapp）
func KickSlots() []string {
	out := make([]string, len(kickSlots))
	copy(out, kickSlots)
	return out
}

// ValidMode 客户端形态是否合法
func ValidMode(mode string) bool {
	switch mode {
	case ModeApp, ModeDesktop, ModeWeb, ModeMiniApp:
		return true
	default:
		return false
	}
}

// ValidOS 宿主系统是否合法
func ValidOS(os string) bool {
	switch os {
	case DeviceIOS, DeviceAndroid, DeviceWindows, DeviceMacOS, DeviceLinux, DeviceHarmonyOS:
		return true
	default:
		return false
	}
}

// IsKickSlot 是否为合法互踢槽（与 Mode 同义，用于 WS 等同槽互踢）
func IsKickSlot(slot string) bool {
	return ValidMode(slot)
}

// IsValidDeviceID 设备 ID 格式
func IsValidDeviceID(deviceID string) bool {
	if deviceID == "" || len(deviceID) < 8 || len(deviceID) > 64 {
		return false
	}
	return true
}