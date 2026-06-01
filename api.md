# API 接口文档

## 基础信息

- **Base URL**: `http://localhost:8080/api`
- **认证方式**: JWT Bearer Token
- **请求格式**: JSON
- **响应格式**: JSON

## 通用响应格式

成功响应直接返回数据对象，错误响应格式：

```json
{
  "error": "错误信息"
}
```

---

## 1. 用户认证接口

### 1.1 用户注册

- **URL**: `POST /register`
- **认证**: 无需
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码(至少6位) |
| role | int | 是 | 角色: 1=HR, 2=候选人 |

- **响应**:

```json
{
  "user_id": 1,
  "message": "注册成功"
}
```

### 1.2 用户登录

- **URL**: `POST /login`
- **认证**: 无需
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |

- **响应**:

```json
{
  "user_id": 1,
  "username": "hr_admin",
  "role": 1,
  "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### 1.3 获取用户信息

- **URL**: `GET /user/info`
- **认证**: 需要
- **响应**:

```json
{
  "user_id": 1,
  "username": "hr_admin",
  "role": 1
}
```

---

## 2. 岗位管理接口

### 2.1 获取岗位列表（公开）

- **URL**: `GET /jobs`
- **认证**: 无需
- **查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认10 |
| keyword | string | 否 | 搜索关键词 |

- **响应**:

```json
{
  "jobs": [
    {
      "id": 1,
      "hr_id": 1,
      "title": "Go后端工程师",
      "description": "负责后端服务开发",
      "requirements": "3年以上Go开发经验",
      "salary": "20k-35k",
      "location": "北京",
      "status": 1,
      "created_at": "2024-01-01 12:00:00"
    }
  ],
  "total": 10
}
```

### 2.2 获取岗位详情（公开）

- **URL**: `GET /jobs/:id`
- **认证**: 无需
- **响应**: 同上单个岗位对象

### 2.3 创建岗位（HR）

- **URL**: `POST /jobs`
- **认证**: 需要（HR角色）
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 岗位名称 |
| description | string | 是 | 岗位描述 |
| requirements | string | 是 | 岗位要求 |
| salary | string | 否 | 薪资范围 |
| location | string | 否 | 工作地点 |

- **响应**:

```json
{
  "job_id": 1,
  "message": "岗位创建成功"
}
```

### 2.4 更新岗位（HR）

- **URL**: `PUT /jobs/:id`
- **认证**: 需要（HR角色，仅能修改自己创建的岗位）
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 岗位名称 |
| description | string | 是 | 岗位描述 |
| requirements | string | 是 | 岗位要求 |
| salary | string | 否 | 薪资范围 |
| location | string | 否 | 工作地点 |
| status | int | 否 | 状态: 1=上架, 2=下架 |

- **响应**:

```json
{
  "message": "岗位更新成功"
}
```

### 2.5 删除岗位（HR）

- **URL**: `DELETE /jobs/:id`
- **认证**: 需要（HR角色，仅能删除自己创建的岗位）
- **响应**:

```json
{
  "message": "岗位删除成功"
}
```

### 2.6 获取HR自己的岗位列表

- **URL**: `GET /hr/jobs`
- **认证**: 需要（HR角色）
- **查询参数**: page, page_size
- **响应**: 同岗位列表

---

## 3. 候选人档案接口

### 3.1 创建个人档案

- **URL**: `POST /profile`
- **认证**: 需要（候选人角色）
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 姓名 |
| phone | string | 是 | 联系电话 |
| education | string | 是 | 最高学历 |
| school | string | 是 | 毕业院校 |
| experience | string | 是 | 工作/项目经历 |
| skills | string | 是 | 核心技能标签(逗号分隔) |

- **响应**:

```json
{
  "profile_id": 1,
  "message": "档案创建成功"
}
```

### 3.2 更新个人档案

- **URL**: `PUT /profile`
- **认证**: 需要（候选人角色）
- **请求体**: 同创建
- **响应**:

```json
{
  "message": "档案更新成功"
}
```

### 3.3 获取个人档案

- **URL**: `GET /profile`
- **认证**: 需要
- **响应**:

```json
{
  "id": 1,
  "user_id": 2,
  "name": "张三",
  "phone": "13800138000",
  "education": "本科",
  "school": "清华大学",
  "experience": "3年Go开发经验...",
  "skills": "Go,Vue,MySQL,Redis",
  "resume_url": "resumes/2/1704067200000.pdf"
}
```

---

## 4. 投递管理接口

### 4.1 投递岗位

- **URL**: `POST /apply`
- **认证**: 需要（候选人角色）
- **前置条件**: 已完善个人资料 + 已上传简历
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| job_id | int64 | 是 | 岗位ID |

- **响应**:

```json
{
  "application_id": 1,
  "message": "投递成功"
}
```

### 4.2 查看岗位投递列表（HR）

- **URL**: `GET /applications/job/:id`
- **认证**: 需要（HR角色，仅能查看自己岗位的投递）
- **查询参数**: page, page_size
- **响应**:

```json
{
  "applications": [
    {
      "id": 1,
      "job_id": 1,
      "job_title": "Go后端工程师",
      "candidate_id": 2,
      "candidate_name": "张三",
      "candidate_phone": "13800138000",
      "candidate_education": "本科",
      "candidate_school": "清华大学",
      "candidate_skills": "Go,Vue,MySQL",
      "resume_url": "resumes/2/1704067200000.pdf",
      "status": 1,
      "created_at": "2024-01-01 12:00:00"
    }
  ],
  "total": 5
}
```

### 4.3 查看HR所有岗位的投递

- **URL**: `GET /hr/applications`
- **认证**: 需要（HR角色）
- **查询参数**: page, page_size
- **响应**: 同上

### 4.4 查看我的投递记录（候选人）

- **URL**: `GET /applications/my`
- **认证**: 需要（候选人角色）
- **查询参数**: page, page_size
- **响应**: 同上

---

## 5. OSS 文件接口

### 5.1 获取上传签名URL

- **URL**: `POST /oss/upload-url`
- **认证**: 需要（候选人角色）
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| filename | string | 是 | 文件名(仅支持.pdf/.doc/.docx) |

- **响应**:

```json
{
  "upload_url": "https://bucket.oss-cn-hangzhou.aliyuncs.com/resumes/2/xxx.pdf?Expires=...",
  "file_key": "resumes/2/1704067200000.pdf"
}
```

- **使用方式**: 前端拿到 upload_url 后，使用 PUT 方法直接上传文件到 OSS

### 5.2 获取下载签名URL

- **URL**: `POST /oss/download-url`
- **认证**: 需要
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| file_key | string | 是 | 文件在OSS中的key |

- **响应**:

```json
{
  "download_url": "https://bucket.oss-cn-hangzhou.aliyuncs.com/resumes/2/xxx.pdf?Expires=..."
}
```

---

## 6. AI 对话接口

### 6.1 发送消息

- **URL**: `POST /chat/send`
- **认证**: 需要（HR角色）
- **请求体**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| message | string | 是 | 用户消息 |

- **响应**:

```json
{
  "reply": "目前系统共收到 15 份投递，其中Go后端工程师岗位最热门，共收到 8 份投递..."
}
```

### 6.2 获取对话历史

- **URL**: `GET /chat/history`
- **认证**: 需要（HR角色）
- **响应**:

```json
{
  "messages": [
    {
      "id": 1,
      "role": "user",
      "content": "目前有多少投递？",
      "created_at": "2024-01-01 12:00:00"
    },
    {
      "id": 2,
      "role": "assistant",
      "content": "目前系统共收到 15 份投递...",
      "created_at": "2024-01-01 12:00:01"
    }
  ]
}
```

---

## 7. gRPC 服务接口

Web 服务通过 gRPC 调用 Logic 服务，以下为 gRPC 服务定义：

| 服务 | 方法 | 说明 |
|------|------|------|
| UserService | Register | 用户注册 |
| UserService | Login | 用户登录 |
| UserService | GetUserInfo | 获取用户信息 |
| JobService | CreateJob | 创建岗位 |
| JobService | UpdateJob | 更新岗位 |
| JobService | DeleteJob | 删除岗位 |
| JobService | GetJob | 获取岗位详情 |
| JobService | ListJobs | 公开岗位列表 |
| JobService | ListHRJobs | HR岗位列表 |
| ProfileService | CreateProfile | 创建档案 |
| ProfileService | UpdateProfile | 更新档案 |
| ProfileService | GetProfile | 获取档案 |
| ApplicationService | Apply | 投递岗位 |
| ApplicationService | ListApplicationsByJob | 按岗位查投递 |
| ApplicationService | ListApplicationsByCandidate | 按候选人查投递 |
| ApplicationService | ListAllApplicationsForHR | HR全部投递 |
| OSSService | GetUploadURL | 获取上传URL |
| OSSService | GetDownloadURL | 获取下载URL |
| ChatService | SendMessage | AI对话 |
| ChatService | GetChatHistory | 对话历史 |

通信协议：gRPC + JSON 编解码，端口 9001
