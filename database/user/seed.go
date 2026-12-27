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

package userseed

import (
	auth_models "beaver/app/account/account_models/auth"
	user_models "beaver/app/account/account_models/user"
	"beaver/utils/pwd"
	"fmt"
	"log"
	"strconv"

	"gorm.io/gorm"
)

const (
	defaultUserPassword = "e10adc3949ba59abbe56e057f20f883e" // MD5("123456")
	seedEmailStart      = 751135380
	seedEmailEnd        = 751135389
	ownerEmailLocal     = 751135385
	ownerUserID         = "100000"
)

// seedAccounts 返回初始化账号列表（邮箱本地段 → userId）
// 751135385 固定为 100000（开放平台默认 owner），其余顺延 100001~100009
func seedAccounts() []struct {
	email  string
	userID string
	nick   string
} {
	accounts := make([]struct {
		email  string
		userID string
		nick   string
	}, 0, seedEmailEnd-seedEmailStart+1)

	nextID := 100001
	for local := seedEmailStart; local <= seedEmailEnd; local++ {
		userID := fmt.Sprintf("%d", nextID)
		if local == ownerEmailLocal {
			userID = ownerUserID
		} else {
			nextID++
		}
		accounts = append(accounts, struct {
			email  string
			userID string
			nick   string
		}{
			email:  fmt.Sprintf("%d@qq.com", local),
			userID: userID,
			nick:   fmt.Sprintf("测试用户%d", local%1000),
		})
	}
	return accounts
}

// InitUserIDSequences 初始化 user_id_sequences（发号器唯一真相源）。
func InitUserIDSequences(db *gorm.DB) error {
	floor := user_models.UserIDSeqFloor - 1
	types := []int8{
		user_models.UserTypeNormal,
		user_models.UserTypeBot,
		user_models.UserTypeDigital,
	}
	for _, userType := range types {
		row := user_models.UserIDSequenceModel{UserType: userType, LastSeq: floor}
		if err := db.Where("user_type = ?", userType).Attrs(row).FirstOrCreate(&row).Error; err != nil {
			return fmt.Errorf("初始化 user_id_sequences(user_type=%d) 失败: %w", userType, err)
		}
	}
	return nil
}

// SyncUserIDSequencesFromUsers 按 users 表现有工号回填各 user_type 的 last_seq。
func SyncUserIDSequencesFromUsers(db *gorm.DB) error {
	types := []int8{
		user_models.UserTypeNormal,
		user_models.UserTypeBot,
		user_models.UserTypeDigital,
	}
	for _, userType := range types {
		target, err := maxUserIDSeqInTable(db, userType)
		if err != nil {
			return err
		}
		result := db.Model(&user_models.UserIDSequenceModel{}).
			Where("user_type = ?", userType).
			Update("last_seq", target)
		if result.Error != nil {
			return fmt.Errorf("对齐发号器(user_type=%d)失败: %w", userType, result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("发号器未初始化(user_type=%d)，请先执行 InitUserIDSequences", userType)
		}
	}
	return nil
}

func maxUserIDSeqInTable(db *gorm.DB, userType int8) (int64, error) {
	floor := user_models.UserIDSeqFloor - 1
	var userIDs []string
	if err := db.Model(&user_models.UserModel{}).
		Where("user_type = ?", userType).
		Pluck("user_id", &userIDs).Error; err != nil {
		return 0, fmt.Errorf("查询用户工号(user_type=%d)失败: %w", userType, err)
	}
	max := floor
	for _, id := range userIDs {
		seq, err := parseUserIDSeq(userType, id)
		if err != nil {
			return 0, fmt.Errorf("工号无法解析(user_type=%d,id=%q): %w", userType, id, err)
		}
		if seq > max {
			max = seq
		}
	}
	return max, nil
}

func parseUserIDSeq(userType int8, userID string) (int64, error) {
	switch userType {
	case user_models.UserTypeNormal:
		seq, err := strconv.ParseInt(userID, 10, 64)
		if err != nil || seq < user_models.UserIDSeqFloor {
			return 0, fmt.Errorf("普通用户工号无效")
		}
		return seq, nil
	case user_models.UserTypeBot:
		return parsePrefixedSeq('B', userID)
	case user_models.UserTypeDigital:
		return parsePrefixedSeq('A', userID)
	default:
		return 0, fmt.Errorf("未知 user_type")
	}
}

func parsePrefixedSeq(prefix byte, userID string) (int64, error) {
	if len(userID) != 7 || userID[0] != prefix {
		return 0, fmt.Errorf("工号格式无效")
	}
	seq, err := strconv.ParseInt(userID[1:], 10, 64)
	if err != nil || seq < user_models.UserIDSeqFloor {
		return 0, fmt.Errorf("工号数字段无效")
	}
	return seq, nil
}

// InitDefaultUser 初始化默认测试账号（用户 + 密码）
func InitDefaultUser(userDB, authDB *gorm.DB) error {
	for _, acc := range seedAccounts() {
		if err := ensureUser(userDB, acc.email, acc.userID, acc.nick); err != nil {
			return err
		}
		if err := ensureCredential(authDB, acc.userID); err != nil {
			return err
		}
	}
	return nil
}

func ensureUser(userDB *gorm.DB, email, userID, nickName string) error {
	var user user_models.UserModel
	err := userDB.Where("email = ?", email).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		user = user_models.UserModel{
			UserID:   userID,
			UserType: user_models.UserTypeNormal,
			NickName: nickName,
			Email:    email,
			Source:   user_models.SourceEmail,
			Status:   1,
			Version:  1,
		}
		if err := userDB.Create(&user).Error; err != nil {
			return fmt.Errorf("创建默认用户失败(%s): %w", email, err)
		}
		log.Printf("创建默认用户成功: userId=%s, email=%s", user.UserID, user.Email)
		return nil
	}
	if err != nil {
		return fmt.Errorf("查询默认用户失败(%s): %w", email, err)
	}
	log.Printf("默认用户已存在: userId=%s, email=%s", user.UserID, user.Email)
	return nil
}

func ensureCredential(authDB *gorm.DB, userID string) error {
	var credential auth_models.AuthCredentialModel
	err := authDB.Where("user_id = ?", userID).First(&credential).Error
	if err == gorm.ErrRecordNotFound {
		hash, err := pwd.HahPwd(defaultUserPassword)
		if err != nil {
			return fmt.Errorf("默认密码哈希失败(userId=%s): %w", userID, err)
		}
		credential = auth_models.AuthCredentialModel{
			UserID:   userID,
			Password: hash,
		}
		if err := authDB.Create(&credential).Error; err != nil {
			return fmt.Errorf("创建默认用户凭证失败(userId=%s): %w", userID, err)
		}
		log.Printf("创建默认用户凭证成功: userId=%s", userID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("查询默认用户凭证失败(userId=%s): %w", userID, err)
	}
	log.Printf("默认用户凭证已存在: userId=%s", userID)
	return nil
}
