# 用户与访客权限验收

## 已验证范围

2026-11-18 使用手册专用数据，最新后端与 Vue 前端完成 **69 项真实 HTTP／浏览器检查，全部通过**，没有模拟接口，也未访问开发数据。

覆盖管理员账号与密码保护、自行提权拦截、公共设置和共享片段保护、个人主题／进度／收藏隔离、跨库访问、角色即时撤权及移动端访客退出。此前亦验证会话撤销、密码恢复和 TVBox 服务端媒体播放。

测试后停止隔离服务并恢复数据；SQLite 完整性、完整逻辑导出与配置哈希均和测试前一致。真实 TVBox 设备、MySQL、GPU 与正式安装包不属于本次验收范围。本记录不表示 PDF 已更新。

## 可复用测试入口

- 权限和数据隔离回归：在 `cm_collectors_server` 执行 `go test ./access ./controllers ./middleware ./models ./utils`。
- 前端账号页面回归：在 `cm_collectors_html` 执行 `yarn.cmd playwright test --config playwright.accounts.config.ts`。此入口使用模拟 API，与真实数据验收分开。
- 最新真实权限验收：`scripts/verify_accounts_admin_live.mjs`；配套快照与恢复：`scripts/accounts_audit_snapshot.py`。
- 其他 `verify_accounts_*.mjs` 保留为专项验收脚本；运行前检查其前置数据与当前产品规则，不作为无需准备即可执行的统一测试套件。

真实测试前先按 [演示环境说明](README.md) 准备 `.local/runtime`，检查脚本中的输出／备份目录（当前按验收日期命名），为新一轮选择独立目录并保持测试、备份、恢复路径一致。快照脚本拒绝覆盖已有备份；不要删除旧备份来绕过保护。

后端从服务端模块编译 `demo/server/main.go`，只在 `.local/runtime` 启动；前端使用 `scripts/vite.config.mjs`。端口固定为 `127.0.0.1:18345/18346`，冲突时退出，不结束其他服务。先备份，再启动服务和测试，最后停止本轮服务、恢复并核对数据。不可使用开发数据库或连接 12345。

## 仓库与本地文件

仓库只保留设计说明、测试源码和本摘要。脚本中的账号密码为测试运行临时创建的演示凭据，不用于实际部署。详细 JSON 报告、截图、日志、配置备份和数据库全部放入已忽略的 `.local/`，不上传 GitHub；历史详细报告已移入 `.local/validation-reports/`。
