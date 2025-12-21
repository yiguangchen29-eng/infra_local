# E2B Infrastructure API 索引

本文档提供 E2B Infrastructure 所有 API 接口的索引，包括 REST API、gRPC 服务和 Connect RPC 服务。

---

## 1. API 概述

E2B Infrastructure 提供三种类型的 API 接口：

| API 类型 | 位置 | 用途 | 协议 |
|---------|------|------|------|
| **REST API** | `packages/api/` | 主要业务接口，提供沙盒和模板管理 | HTTP/JSON |
| **Edge REST API** | `packages/api/` | 边缘节点服务发现和监控 | HTTP/JSON |
| **gRPC - Orchestrator** | `packages/orchestrator/` | VM 编排、沙盒生命周期管理 | gRPC |
| **gRPC - Template Manager** | `packages/orchestrator/` | 模板构建管理 | gRPC |
| **Connect RPC - Envd** | `packages/envd/` | VM 内进程和文件系统管理 | Connect RPC |

**基础 URL**：
- 主 API: `https://api.e2b.app`

---

## 2. 认证方式

### 2.1 API Key 认证
```http
X-API-Key: <your-api-key>
```
用于大多数 API 操作，包括沙盒和模板管理。

### 2.2 Access Token 认证
```http
Authorization: Bearer <access_token>
```
用于需要用户身份验证的操作。

### 2.3 Supabase Token 认证
```http
X-Supabase-Token: <token>
X-Supabase-Team: <team_id>
```
用于前端/Dashboard 集成。

### 2.4 Admin Token 认证
```http
X-Admin-Token: <admin_token>
```
用于管理员操作，如节点管理。

---

## 3. REST API 端点索引

### 3.1 健康检查

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/health` | 主健康检查 |

### 3.2 沙盒管理 (Sandboxes)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/sandboxes` | 列出所有运行中的沙盒 | ApiKey / Supabase |
| POST | `/sandboxes` | 从模板创建沙盒 | ApiKey / Supabase |
| GET | `/v2/sandboxes` | 列出所有沙盒（支持分页和状态过滤） | ApiKey / Supabase |
| GET | `/sandboxes/{sandboxID}` | 获取沙盒详情 | ApiKey / Supabase |
| DELETE | `/sandboxes/{sandboxID}` | 终止沙盒 | ApiKey / Supabase |
| GET | `/sandboxes/{sandboxID}/logs` | 获取沙盒日志 | ApiKey / Supabase |
| GET | `/sandboxes/{sandboxID}/metrics` | 获取沙盒指标 | ApiKey / Supabase |
| GET | `/sandboxes/metrics` | 批量获取多个沙盒指标 | ApiKey / Supabase |
| POST | `/sandboxes/{sandboxID}/pause` | 暂停沙盒 | ApiKey / Supabase |
| POST | `/sandboxes/{sandboxID}/resume` | 恢复沙盒 (deprecated) | ApiKey / Supabase |
| POST | `/sandboxes/{sandboxID}/connect` | 连接沙盒（自动恢复暂停的沙盒） | ApiKey / Supabase |
| POST | `/sandboxes/{sandboxID}/timeout` | 设置沙盒超时时间 | ApiKey / Supabase |
| POST | `/sandboxes/{sandboxID}/refreshes` | 刷新沙盒生存时间 | ApiKey / Supabase |

### 3.3 模板管理 (Templates)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/templates` | 列出所有模板 | ApiKey / AccessToken / Supabase |
| POST | `/templates` | 创建新模板 (deprecated) | AccessToken / Supabase |
| POST | `/v2/templates` | 创建新模板 V2 (deprecated) | ApiKey / Supabase |
| POST | `/v3/templates` | 创建新模板 V3 | ApiKey / Supabase |
| GET | `/templates/{templateID}` | 获取模板及其构建列表 | ApiKey / Supabase |
| POST | `/templates/{templateID}` | 重建模板 (deprecated) | AccessToken / Supabase |
| DELETE | `/templates/{templateID}` | 删除模板 | ApiKey / AccessToken / Supabase |
| PATCH | `/templates/{templateID}` | 更新模板 | ApiKey / AccessToken / Supabase |
| GET | `/templates/{templateID}/files/{hash}` | 获取构建文件上传链接 | ApiKey / AccessToken / Supabase |

### 3.4 模板构建 (Template Builds)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| POST | `/templates/{templateID}/builds/{buildID}` | 启动构建 (deprecated) | AccessToken / Supabase |
| POST | `/v2/templates/{templateID}/builds/{buildID}` | 启动构建 V2 | ApiKey / Supabase |
| GET | `/templates/{templateID}/builds/{buildID}/status` | 获取构建状态 | ApiKey / AccessToken / Supabase |
| GET | `/templates/{templateID}/builds/{buildID}/logs` | 获取构建日志 | ApiKey / AccessToken / Supabase |

### 3.5 团队管理 (Teams)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/teams` | 列出所有团队 | AccessToken / Supabase |
| GET | `/teams/{teamID}/metrics` | 获取团队指标 | ApiKey / Supabase |
| GET | `/teams/{teamID}/metrics/max` | 获取团队最大指标 | ApiKey / Supabase |

### 3.6 Access Token 管理

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| POST | `/access-tokens` | 创建访问令牌 | Supabase |
| DELETE | `/access-tokens/{accessTokenID}` | 删除访问令牌 | Supabase |

### 3.7 API Key 管理

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/api-keys` | 列出团队 API Keys | Supabase |
| POST | `/api-keys` | 创建团队 API Key | Supabase |
| PATCH | `/api-keys/{apiKeyID}` | 更新 API Key | Supabase |
| DELETE | `/api-keys/{apiKeyID}` | 删除 API Key | Supabase |

### 3.8 节点管理 (Admin)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/nodes` | 列出所有节点 | AdminToken |
| GET | `/nodes/{nodeID}` | 获取节点详情 | AdminToken |
| POST | `/nodes/{nodeID}` | 更改节点状态 | AdminToken |
| POST | `/admin/teams/{teamID}/sandboxes/kill` | 终止团队所有沙盒 | AdminToken |

---

## 4. Edge API 端点索引

Edge API 用于边缘节点服务发现和监控。

### 4.1 健康检查

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/health/traffic` | 流量代理健康检查 |
| GET | `/health/machine` | 机器状态健康检查 |

### 4.2 节点信息

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/v1/info` | 获取边缘服务信息 | - |

### 4.3 服务发现 (Service Discovery)

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/v1/service-discovery/nodes` | 获取所有集群节点 | ApiKey |
| POST | `/v1/service-discovery/nodes/drain` | 标记节点为 draining | ApiKey |
| POST | `/v1/service-discovery/nodes/kill` | 终止节点 | ApiKey |
| GET | `/v1/service-discovery/nodes/orchestrators` | 获取所有编排器 | ApiKey |

### 4.4 沙盒监控

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/v1/sandboxes/{sandboxID}/logs` | 获取沙盒日志 | ApiKey |
| GET | `/v1/sandboxes/{sandboxID}/metrics` | 获取沙盒时序指标 | ApiKey |
| GET | `/v1/sandboxes/metrics` | 批量获取沙盒指标 | ApiKey |

### 4.5 模板构建日志

| 方法 | 端点 | 描述 | 认证 |
|------|------|------|------|
| GET | `/v1/templates/builds/{buildID}/logs` | 获取构建日志 | ApiKey |

---

## 5. gRPC 服务索引

### 5.1 SandboxService (orchestrator.proto)

**包名**: `orchestrator`

用于 VM 沙盒的生命周期管理。

| 方法 | 请求类型 | 响应类型 | 描述 |
|------|----------|----------|------|
| `Create` | `SandboxCreateRequest` | `SandboxCreateResponse` | 创建沙盒 |
| `Update` | `SandboxUpdateRequest` | `Empty` | 更新沙盒 |
| `List` | `Empty` | `SandboxListResponse` | 列出沙盒 |
| `Delete` | `SandboxDeleteRequest` | `Empty` | 删除沙盒 |
| `Pause` | `SandboxPauseRequest` | `Empty` | 暂停沙盒 |
| `ListCachedBuilds` | `Empty` | `SandboxListCachedBuildsResponse` | 列出缓存的构建 |

**核心消息结构**:
- `SandboxConfig`: 沙盒配置（模板ID、资源配置、环境变量等）
- `SandboxNetworkConfig`: 网络配置（出入站规则）
- `RunningSandbox`: 运行中沙盒信息

### 5.2 TemplateService (template-manager.proto)

**包名**: `template-manager`

用于模板构建管理。

| 方法 | 请求类型 | 响应类型 | 描述 |
|------|----------|----------|------|
| `TemplateCreate` | `TemplateCreateRequest` | `Empty` | 创建模板 |
| `TemplateBuildStatus` | `TemplateStatusRequest` | `TemplateBuildStatusResponse` | 获取构建状态 |
| `TemplateBuildDelete` | `TemplateBuildDeleteRequest` | `Empty` | 删除构建 |
| `InitLayerFileUpload` | `InitLayerFileUploadRequest` | `InitLayerFileUploadResponse` | 初始化层文件上传 |

**核心消息结构**:
- `TemplateConfig`: 模板配置（资源、镜像来源、构建步骤）
- `TemplateBuildState`: 构建状态枚举 (Building, Failed, Completed)
- `FromImageRegistry`: Docker 镜像仓库认证配置

---

## 6. Connect RPC 服务索引 (Envd)

Envd 运行在 VM 内部，提供进程和文件系统管理。

### 6.1 Process Service (process.proto)

**包名**: `process`

用于 VM 内进程管理。

| 方法 | 请求类型 | 响应类型 | 描述 |
|------|----------|----------|------|
| `List` | `ListRequest` | `ListResponse` | 列出进程 |
| `Connect` | `ConnectRequest` | `stream ConnectResponse` | 连接到进程 |
| `Start` | `StartRequest` | `stream StartResponse` | 启动进程 |
| `Update` | `UpdateRequest` | `UpdateResponse` | 更新进程 (PTY 大小) |
| `StreamInput` | `stream StreamInputRequest` | `StreamInputResponse` | 流式输入 |
| `SendInput` | `SendInputRequest` | `SendInputResponse` | 发送输入 |
| `SendSignal` | `SendSignalRequest` | `SendSignalResponse` | 发送信号 |

**核心消息结构**:
- `ProcessConfig`: 进程配置（命令、参数、环境变量、工作目录）
- `PTY`: 伪终端配置
- `ProcessEvent`: 进程事件（启动、数据、结束）
- `Signal`: 信号枚举 (SIGTERM=15, SIGKILL=9)

### 6.2 Filesystem Service (filesystem.proto)

**包名**: `filesystem`

用于 VM 内文件系统操作。

| 方法 | 请求类型 | 响应类型 | 描述 |
|------|----------|----------|------|
| `Stat` | `StatRequest` | `StatResponse` | 获取文件信息 |
| `MakeDir` | `MakeDirRequest` | `MakeDirResponse` | 创建目录 |
| `Move` | `MoveRequest` | `MoveResponse` | 移动文件/目录 |
| `ListDir` | `ListDirRequest` | `ListDirResponse` | 列出目录内容 |
| `Remove` | `RemoveRequest` | `RemoveResponse` | 删除文件/目录 |
| `WatchDir` | `WatchDirRequest` | `stream WatchDirResponse` | 监听目录变化 |
| `CreateWatcher` | `CreateWatcherRequest` | `CreateWatcherResponse` | 创建监听器 |
| `GetWatcherEvents` | `GetWatcherEventsRequest` | `GetWatcherEventsResponse` | 获取监听事件 |
| `RemoveWatcher` | `RemoveWatcherRequest` | `RemoveWatcherResponse` | 移除监听器 |

**核心消息结构**:
- `EntryInfo`: 文件/目录信息（名称、类型、大小、权限等）
- `FileType`: 文件类型枚举 (FILE, DIRECTORY)
- `EventType`: 事件类型枚举 (CREATE, WRITE, REMOVE, RENAME, CHMOD)
- `FilesystemEvent`: 文件系统事件

---

## 7. API 规范文件位置

| 文件 | 描述 |
|------|------|
| [spec/openapi.yml](../../../spec/openapi.yml) | 主 OpenAPI 规范 |
| [spec/openapi-edge.yml](../../../spec/openapi-edge.yml) | Edge API OpenAPI 规范 |
| [packages/orchestrator/orchestrator.proto](../../../packages/orchestrator/orchestrator.proto) | Orchestrator gRPC 定义 |
| [packages/orchestrator/template-manager.proto](../../../packages/orchestrator/template-manager.proto) | Template Manager gRPC 定义 |
| [packages/envd/spec/process/process.proto](../../../packages/envd/spec/process/process.proto) | Process Service Proto |
| [packages/envd/spec/filesystem/filesystem.proto](../../../packages/envd/spec/filesystem/filesystem.proto) | Filesystem Service Proto |

---

## 8. 常用响应码

| 状态码 | 描述 |
|--------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 202 | 已接受（异步操作） |
| 204 | 成功（无内容） |
| 400 | 错误请求 |
| 401 | 认证失败 |
| 403 | 禁止访问 |
| 404 | 未找到 |
| 409 | 冲突 |
| 500 | 服务器错误 |

---

*文档生成时间: 2024-12*
