/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package update_models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"beaver/common/models"
)

// InstallMethod 安装方式。不同安装方式在 InstallPackage 里带各自的差异化配置。
type InstallMethod string

const (
	// InstallMethodSelfHosted 自托管安装包，走服务端版本决策与动态 latest.yml。
	InstallMethodSelfHosted InstallMethod = "self_hosted"
	// InstallMethodStore 应用商店包，参与灰度/强更决策但不进桌面 latest.yml。
	InstallMethodStore InstallMethod = "store"
)

// UpdateType 升级类型。用数字标识升级来源，便于落库与接口传输。
type UpdateType int

const (
	// UpdateTypeSelfHosted 自己升级（self_hosted），取值 1。
	UpdateTypeSelfHosted UpdateType = 1
	// UpdateTypeStore 商店（store），取值 2。
	UpdateTypeStore UpdateType = 2
)

// InstallPackage 是「安装方式差异化配置」的容器，作为 JSON 聚合成一列。
// 包本身的通用属性（大小、SHA512）在 UpdateVersion 上，不在这里重复；
// 后续不同 installMethod 各自要带的配置（如商店包标识、商店页参数）也加在这里。
type InstallPackage struct {
	Type        UpdateType `json:"type,omitempty"`        // 升级类型：1=自己升级（self_hosted），2=商店（store）
	BlockMapUrl string     `json:"blockMapUrl,omitempty"` // 仅 self_hosted：electron-updater 差分更新块映射地址
}

// Value 把 InstallPackage 序列化为数据库 longtext 列。
func (p *InstallPackage) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// Scan 把数据库列反序列化为 InstallPackage。
func (p *InstallPackage) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, p)
}

// UpdateVersion 一条发布记录。包的大小与校验是所有安装方式共有的属性，直接落在本表；
// 只有随安装方式变化的那部分配置才进 InstallPackage。
type UpdateVersion struct {
	models.Model
	ArchitectureID uint          `json:"architectureId" gorm:"index"`
	Version        string        `json:"version"`
	FileUrl        string        `json:"fileUrl" gorm:"type:varchar(512)"`
	Description    string        `json:"description"`
	ReleaseNotes   string        `json:"releaseNotes"`
	InstallMethod  InstallMethod `json:"installMethod" gorm:"type:varchar(32);default:'self_hosted'"`
	Type           UpdateType    `json:"type"` // 升级类型：1=自己升级（self_hosted），2=商店（store）
	// Size 安装包字节数。任何安装方式都有包大小，商店包也照实登记。
	Size int64 `json:"size"`
	// Sha512 安装包 SHA512（base64）。仅自托管包能从构建产物取到；商店包由商店侧校验，留空。
	Sha512 string `json:"sha512" gorm:"type:varchar(128)"`
	// Package 安装方式的差异化配置，仅自托管包需要；商店包留空。
	Package *InstallPackage `gorm:"type:longtext" json:"package"`
}
