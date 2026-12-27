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

package main

import (
	auth_models "beaver/app/account/account_models/auth"
	user_models "beaver/app/account/account_models/user"
	emoji_models "beaver/app/asset/asset_models/emoji"
	file_models "beaver/app/asset/asset_models/file"
	datasync_models "beaver/app/datasync/datasync_models/datasync"
	message_models "beaver/app/message/message_models/chat"
	notification_models "beaver/app/notification/notification_models/notification"
	feedback_models "beaver/app/platform/platform_models/feedback"
	report_models "beaver/app/platform/platform_models/report"
	update_models "beaver/app/platform/platform_models/update"
	workbench_models "beaver/app/platform/platform_models/workbench"
	friend_models "beaver/app/relation/relation_models/friend"
	group_models "beaver/app/relation/relation_models/group"
	"beaver/core/coregorm"
	fileseed "beaver/database/file"
	"beaver/database/platform"
	userseed "beaver/database/user"
	"flag"
	"fmt"

	"gorm.io/gorm"
)

const (
	// 本地初始化连接凭据：要连别的实例时自己替换这两行
	mysqlUser = "root:123456"
	mysqlAddr = "127.0.0.1:3306"
)

// dbDSN 按库名拼出完整连接串；dbName 为空时连接实例本身（用于 CREATE DATABASE）
func dbDSN(dbName string) string {
	return fmt.Sprintf("%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", mysqlUser, mysqlAddr, dbName)
}

type Options struct {
	DB bool
}

// go run main.go -db
func main() {
	var opt Options
	flag.BoolVar(&opt.DB, "db", false, "db")
	flag.Parse()

	if !opt.DB {
		return
	}

	serverDB := coregorm.InitGorm(dbDSN(""))

	databases := []string{
		"beaver_account", "beaver_relation", "beaver_message",
		"beaver_asset", "beaver_notification",
		"beaver_platform", "beaver_datasync",
	}
	for _, name := range databases {
		if err := serverDB.Exec("CREATE DATABASE IF NOT EXISTS `" + name + "` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
			fmt.Printf("创建数据库 %s 失败: %v\n", name, err)
			return
		}
	}

	migrations := []struct {
		name string
		run  func(*gorm.DB) error
	}{
		{
			name: "beaver_account",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&user_models.UserModel{}, &user_models.UserChangeLogModel{}, &user_models.UserSettingModel{},
					&auth_models.AuthCredentialModel{}, &auth_models.AuthDeviceModel{},
					&user_models.UserIDSequenceModel{},
				)
			},
		},
		{
			name: "beaver_relation",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&friend_models.FriendModel{},
					&friend_models.FriendVerifyModel{},
					&friend_models.FriendBlockModel{},
					&group_models.GroupModel{},
					&group_models.GroupMemberModel{},
					&group_models.GroupJoinRequestModel{},
					&group_models.GroupMemberChangeLogModel{},
					&group_models.GroupInviteLinkModel{},
				)
			},
		},
		{
			name: "beaver_message",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&message_models.ChatMessage{},
					&message_models.ChatConversationMeta{},
					&message_models.ChatUserConversation{},
					&message_models.ChatUserDelete{},
					&message_models.ChatMessageMedia{},
					&message_models.ChatForward{},
					&message_models.ChatMessageReaction{},
				)
			},
		},
		{
			name: "beaver_asset",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&emoji_models.EmojiPackage{},
					&emoji_models.Emoji{},
					&emoji_models.EmojiPackageEmoji{},
					&emoji_models.EmojiPackageCollect{},
					&emoji_models.EmojiCollectEmoji{},
					&file_models.FileModel{},
				)
			},
		},
		{
			name: "beaver_notification",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&notification_models.NotificationEvent{},
					&notification_models.NotificationInbox{},
					&notification_models.NotificationRead{},
					&notification_models.PushRegistrationModel{},
				)
			},
		},
		{
			name: "beaver_platform",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&feedback_models.FeedbackModel{},
					&report_models.ContentReportModel{},
					&update_models.UpdateApp{},
					&update_models.UpdateArchitecture{},
					&update_models.UpdateVersion{},
					&update_models.UpdateReleasePolicy{},
					&update_models.UpdateReport{},
					&workbench_models.WorkbenchApp{},
				)
			},
		},
		{
			name: "beaver_datasync",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(&datasync_models.DatasyncModel{})
			},
		},
	}

	for _, m := range migrations {
		db := coregorm.InitGorm(dbDSN(m.name))
		db.Exec("SET FOREIGN_KEY_CHECKS = 0")
		if err := m.run(db); err != nil {
			fmt.Printf("%s 表结构生成失败: %v\n", m.name, err)
			return
		}
		db.Exec("SET FOREIGN_KEY_CHECKS = 1")
		fmt.Printf("%s 表结构生成成功\n", m.name)
	}

	fileDB := coregorm.InitGorm(dbDSN("beaver_asset"))
	platformDB := coregorm.InitGorm(dbDSN("beaver_platform"))
	userDB := coregorm.InitGorm(dbDSN("beaver_account"))
	authDB := userDB
	_ = fileseed.InitDefaultFiles(fileDB)
	_ = platform.InitPlatform(platformDB)
	if err := userseed.InitUserIDSequences(userDB); err != nil {
		fmt.Printf("用户工号发号器初始化失败: %v\n", err)
		return
	}
	if err := userseed.InitDefaultUser(userDB, authDB); err != nil {
		fmt.Printf("默认用户初始化失败: %v\n", err)
		return
	}
	if err := userseed.SyncUserIDSequencesFromUsers(userDB); err != nil {
		fmt.Printf("工号发号器与用户表对齐失败: %v\n", err)
		return
	}
	fmt.Println("所有库表结构生成完成")
}
