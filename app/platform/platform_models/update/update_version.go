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

package update_models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"beaver/common/models"
)

// 升级类型取值，落库与接口传输都用裸数字。
const (
	UpdateTypeSelfHosted = 1 // 自己升级：走服务端版本决策与动态 latest.yml
	UpdateTypeStore      = 2 // 商店：参与灰度/强更决策，不进桌面 latest.yml
)

// InstallPackage 是「升级类型差异化配置」的容器，作为 JSON 聚合成一列。
// 包本身的通用属性（大小、MD5）在 UpdateVersion 上，不在这里重复；
// 每个升级类型只填自己的子对象，互不污染。
type InstallPackage struct {
	// Type 与 UpdateVersion.Type 同值冗余：单看这一列就知道该解析哪个子对象，读侧不用回表拼。
	Type       int                `json:"type"`
	SelfHosted *SelfHostedPackage `json:"selfHosted,omitempty"` // 升级类型=1 自己升级
	Store      *StorePackage      `json:"store,omitempty"`      // 升级类型=2 商店
}

// SelfHostedPackage 自己升级（自托管安装包）的差异化配置。
type SelfHostedPackage struct {
	BlockMapUrl string `json:"blockMapUrl,omitempty"`
	Sha512      string `json:"sha512,omitempty"`
}

type StorePackage struct{}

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

// UpdateVersion 一条发布记录。包的大小与校验是所有升级类型共有的属性，直接落在本表；
// 只有随升级类型变化的那部分配置才进 InstallPackage。
type UpdateVersion struct {
	models.Model
	ArchitectureID uint            `json:"architectureId" gorm:"index"`
	Version        string          `json:"version"`
	FileUrl        string          `json:"fileUrl" gorm:"type:varchar(512)"`
	Description    string          `json:"description"`
	ReleaseNotes   string          `json:"releaseNotes"`
	Type           int             `json:"type" gorm:"not null;default:1"` // 升级类型：1=自己升级，2=商店
	Size           int64           `json:"size"`
	Md5            string          `json:"md5" gorm:"type:varchar(32)"`
	Package        *InstallPackage `gorm:"type:longtext" json:"package"`
}
