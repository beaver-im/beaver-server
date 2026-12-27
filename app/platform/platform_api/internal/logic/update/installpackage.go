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

package update

import (
	"beaver/app/platform/platform_api/internal/types"
	"beaver/app/platform/platform_models/update"
)

// toModelPackage 把协议对象转成落库形态；整体缺省返回 nil，保持「未填写」语义。
// typ 是记录上的权威升级类型，写进 blob 里做冗余，读侧不用回表。
func toModelPackage(p *types.InstallPackage, typ int) *update_models.InstallPackage {
	if p == nil {
		return nil
	}
	pkg := &update_models.InstallPackage{Type: typ}
	if p.SelfHosted != nil {
		pkg.SelfHosted = &update_models.SelfHostedPackage{
			BlockMapUrl: p.SelfHosted.BlockMapUrl,
			Sha512:      p.SelfHosted.Sha512,
		}
	}
	if p.Store != nil {
		pkg.Store = &update_models.StorePackage{}
	}
	return pkg
}

// toProtoPackage 把落库形态转回协议对象；typ 取记录上的 type，覆盖 blob 里的冗余值，
// 保证历史脏数据不会让前端拿到和记录不一致的类型。
func toProtoPackage(p *update_models.InstallPackage, typ int) *types.InstallPackage {
	if p == nil {
		return nil
	}
	pkg := &types.InstallPackage{Type: typ}
	if p.SelfHosted != nil {
		pkg.SelfHosted = &types.SelfHostedPackage{
			BlockMapUrl: p.SelfHosted.BlockMapUrl,
			Sha512:      p.SelfHosted.Sha512,
		}
	}
	if p.Store != nil {
		pkg.Store = &types.StorePackage{}
	}
	return pkg
}
