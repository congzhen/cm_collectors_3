# AI 文档总索引

## Architecture

- [项目地图](architecture/project-map.md)：项目定位、顶层结构、后端、前端、桌面与辅助工具、配置和数据边界。

## Development

- [开发指南](development/development-guide.md)：环境依赖、常用命令、构建发布、Docker、提交约定和维护注意事项。

## Design

- [自动追加导入](design/automatic-append.md)：目录范围、文件稳定观察、剧集追加、任务调度与验收。

- [云播外挂字幕方案](design/cloud-play-subtitles.md)：首版已实现，待实机验收，复用分集字幕接口，兼容原始流和 M3U8。

- [用户、角色、访客与 TVBox 访问控制](design/user-access.md)：默认兼容模式、角色授权、数据保留、密码恢复及独立订阅。

- [大屏移动设备播放器](design/tablet-player.md)：后台控制桌面播放页与弹窗的播放器，支持 PC 全屏触控唤出控制条。
- [设计文档目录](design/README.md)：用于沉淀功能设计、技术方案和重要决策。
- [Gfriends 演员头像库设计](design/performer-avatar-library.md)：独立头像数据文件、匹配策略、单人和批量更新流程。
- [视频元数据采集与历史补齐设计](design/video-metadata-collection.md)：视频元数据表、旧数据迁移、统一触发去重、手动补齐和多库计划任务方案。

- [文件库公共基础配置](design/shared-library-config.md)：按分组跟随、独立字段边界、分期提交和回归验证。

- [视频片段收藏与画面预览](design/video-moments-previews.md)：片段收藏、时间轴、进度条预览、手动删除和缓存容量管理。

- [资源关联组](design/resource-association-groups.md)：同库资源关联、当前页叠牌展示、点击式管理和独立显示开关。

- [资源快捷评星](design/resource-quick-stars.md)：本库独立开启、桌面点击与拖动评星、各展示模式适配及保存同步。

- [文件库分类浏览](design/category-browse.md)：演员／标签归集、当前筛选跟随、按上限拆组、独立封面与展开样式及组内导航。

## Testing

- [测试指南](testing/testing-guide.md)：已有测试入口、建议验证方式和验收清单。
