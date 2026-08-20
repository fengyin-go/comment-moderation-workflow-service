# 评论审核服务（comment-moderation）

一个纯 Go 标准库实现的评论审核后端服务：管理内容、评论、审核规则，提供评论自动审核（规则引擎）、人工审核、举报处理与统计报表。

## 技术栈

- 纯 Go 标准库（`net/http`），零第三方依赖
- 标准分层：`cmd` / `internal(app|config|model|store|service|handler)` / `pkg`
- 内存存储（`sync.RWMutex` 保证并发安全）

## 运行

```bash
go run ./cmd/server
# 可选环境变量：PORT(默认 8080)、ADDR、MAX_PAGE_SIZE(默认 100)、LOG_LEVEL(debug|info|warn|error)
```

## 核心特性

- **规则引擎自动审核**：评论创建时按优先级匹配规则，支持三种规则类型
  - `keyword`：子串包含匹配
  - `regex`：正则表达式匹配
  - `blacklist`：逗号分隔的黑名单词条匹配
  - 动作：`block`（直接拒绝）/ `flag`（标记待人工审核）
- **人工审核**：`pending -> approved/rejected` 状态机，审核记录留痕
- **批量审核**：一次审核多条评论，返回成功/失败计数
- **举报处理**：`pending -> resolved/dismissed` 状态机
- **评论回复**：通过 `parent_id` 形成回复链
- **评论点赞/点踩**：同一用户对同一评论仅一条记录，可改票、取消
- **统计报表**：全局评论各状态计数、审核通过率、举报统计、按内容聚合

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/contents` | 创建内容 |
| GET | `/api/contents` | 内容列表（`status`/`keyword` 筛选，分页） |
| GET | `/api/contents/{id}` | 内容详情 |
| PUT | `/api/contents/{id}` | 更新内容 |
| DELETE | `/api/contents/{id}` | 删除内容 |
| POST | `/api/contents/{id}/publish` | 发布内容 |
| POST | `/api/contents/{id}/archive` | 归档内容 |
| POST | `/api/comments` | 创建评论（自动审核） |
| GET | `/api/comments` | 评论列表（多条件筛选，分页） |
| GET | `/api/comments/{id}` | 评论详情 |
| DELETE | `/api/comments/{id}` | 删除评论 |
| POST | `/api/comments/{id}/review` | 人工审核评论 |
| POST | `/api/comments/batch-review` | 批量审核评论 |
| GET | `/api/comments/{id}/replies` | 评论回复列表 |
| POST | `/api/comments/{id}/vote` | 点赞/点踩 |
| GET | `/api/comments/{id}/votes` | 评论投票列表 |
| DELETE | `/api/comments/{id}/vote` | 取消投票 |
| POST | `/api/rules` | 创建审核规则 |
| GET | `/api/rules` | 规则列表（按优先级排序） |
| GET | `/api/rules/{id}` | 规则详情 |
| PUT | `/api/rules/{id}` | 更新规则 |
| DELETE | `/api/rules/{id}` | 删除规则 |
| GET | `/api/review-records` | 审核记录列表 |
| POST | `/api/reports` | 举报评论 |
| GET | `/api/reports` | 举报列表（`status` 筛选） |
| GET | `/api/reports/{id}` | 举报详情 |
| POST | `/api/reports/{id}/resolve` | 处理举报（核实违规） |
| POST | `/api/reports/{id}/dismiss` | 驳回举报（未违规） |
| GET | `/api/stats` | 全局统计报表 |

## 冒烟示例

```bash
# 1. 发布内容
curl -s -X POST localhost:8080/api/contents -d '{"title":"文章","body":"正文","author_id":"u1"}' 
curl -s -X POST localhost:8080/api/contents/<内容ID>/publish
# 2. 配置审核规则（命中"广告"直接拒绝）
curl -s -X POST localhost:8080/api/rules -d '{"name":"广告词","type":"keyword","pattern":"广告","action":"block","enabled":true}'
# 3. 创建评论（自动审核）
curl -s -X POST localhost:8080/api/comments -d '{"content_id":"<内容ID>","author_id":"u2","body":"这是广告"}'
# 4. 查看统计
curl -s localhost:8080/api/stats
```
