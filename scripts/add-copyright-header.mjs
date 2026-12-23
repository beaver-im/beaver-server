/**
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 批量为仓库下 .go 添加或更新文件头版权注释（中英双语）。
 * 用法（仓库根目录）: node scripts/add-copyright-header.mjs
 */

import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const repoRoot = path.resolve(__dirname, '..')

const MARKER = 'SPDX-License-Identifier: Apache-2.0'
const PROJECT = 'beaver-server'
const REPO_URL = 'https://github.com/beaver-im/beaver-server'

const GO_HEADER = `/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: ${PROJECT}
 * ${REPO_URL}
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

`

const SKIP_DIRS = new Set([
  'node_modules',
  'dist',
  'build',
  '.git',
  'deploy',
  'docker',
  'static',
  'template',
])

const SKIP_NAME_RE = /\.(pb|gen)\.go$/i
const GO_HEADER_RE = /^(\uFEFF)?\/\*[\s\S]*?\*\/\s*/

function walk(dir, files = []) {
  if (!fs.existsSync(dir)) return files
  for (const name of fs.readdirSync(dir)) {
    const full = path.join(dir, name)
    const stat = fs.statSync(full)
    if (stat.isDirectory()) {
      if (SKIP_DIRS.has(name) || name.startsWith('.')) continue
      walk(full, files)
      continue
    }
    if (path.extname(name) !== '.go') continue
    if (SKIP_NAME_RE.test(name)) continue
    files.push(full)
  }
  return files
}

function stripBom(content) {
  return content.charCodeAt(0) === 0xFEFF ? content.slice(1) : content
}

function isOurHeader(content) {
  const head = content.slice(0, 1200)
  return head.includes(MARKER) || /Copyright\s*\(c\)\s*20\d{2}.*Beaver/i.test(head)
}

function hasCurrentHeader(content) {
  const head = content.slice(0, 1200)
  return head.includes(MARKER) && head.includes(`Project: ${PROJECT}`)
}

function stripExistingHeader(content) {
  let body = stripBom(content)
  if (GO_HEADER_RE.test(body) && isOurHeader(body)) {
    body = body.replace(GO_HEADER_RE, '')
  }
  if (isOurHeader(body) && body.trimStart().startsWith('/*')) {
    const end = body.indexOf('*/')
    if (end >= 0) body = body.slice(end + 2).replace(/^\r?\n+/, '')
  }
  return body
}

function injectHeader(content) {
  if (hasCurrentHeader(content)) return null
  const body = stripExistingHeader(content)
  return `${GO_HEADER}${body}`
}

function main() {
  const files = walk(repoRoot)
  let changed = 0
  let skipped = 0
  for (const file of files) {
    const original = fs.readFileSync(file, 'utf8')
    const next = injectHeader(original)
    if (next == null || next === original) {
      skipped += 1
      continue
    }
    changed += 1
    fs.writeFileSync(file, next, 'utf8')
    console.log(`updated: ${path.relative(repoRoot, file)}`)
  }
  console.log(`\nDone. files=${files.length}, updated=${changed}, skipped=${skipped}`)
}

main()
