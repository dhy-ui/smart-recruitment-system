# 数据库设计文档

## 数据库：recruitment_system

### 1. 用户表 (users)

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 用户ID |
| username | VARCHAR(50) | UNIQUE, NOT NULL | 用户名 |
| password | VARCHAR(255) | NOT NULL | 密码(bcrypt加密) |
| role | TINYINT | NOT NULL | 角色: 1=HR, 2=候选人 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE | 更新时间 |

### 2. 候选人档案表 (candidate_profiles)

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 档案ID |
| user_id | BIGINT | UNIQUE, FOREIGN KEY → users.id | 关联用户ID |
| name | VARCHAR(50) | NOT NULL | 姓名 |
| phone | VARCHAR(20) | NOT NULL | 联系电话 |
| education | VARCHAR(50) | NOT NULL | 最高学历 |
| school | VARCHAR(100) | NOT NULL | 毕业院校 |
| experience | TEXT | NOT NULL | 工作/项目经历 |
| skills | VARCHAR(500) | NOT NULL | 核心技能标签(逗号分隔) |
| resume_url | VARCHAR(500) | | OSS简历文件路径 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE | 更新时间 |

### 3. 岗位表 (jobs)

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 岗位ID |
| hr_id | BIGINT | FOREIGN KEY → users.id, NOT NULL | 发布HR的用户ID |
| title | VARCHAR(100) | NOT NULL | 岗位名称 |
| description | TEXT | NOT NULL | 岗位描述 |
| requirements | TEXT | NOT NULL | 岗位要求 |
| salary | VARCHAR(50) | | 薪资范围 |
| location | VARCHAR(100) | | 工作地点 |
| status | TINYINT | NOT NULL, DEFAULT 1 | 状态: 1=上架, 2=下架 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE | 更新时间 |

### 4. 投递记录表 (applications)

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 投递ID |
| job_id | BIGINT | FOREIGN KEY → jobs.id, NOT NULL | 岗位ID |
| candidate_id | BIGINT | FOREIGN KEY → users.id, NOT NULL | 候选人用户ID |
| status | TINYINT | NOT NULL, DEFAULT 1 | 状态: 1=已投递, 2=已查看, 3=通过, 4=拒绝 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 投递时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE | 更新时间 |

**唯一约束**: UNIQUE(job_id, candidate_id) — 同一候选人不可重复投递同一岗位

### 5. AI对话历史表 (chat_histories)

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGINT | PRIMARY KEY, AUTO_INCREMENT | 记录ID |
| hr_id | BIGINT | FOREIGN KEY → users.id, NOT NULL | HR用户ID |
| role | VARCHAR(20) | NOT NULL | 消息角色: user/assistant |
| content | TEXT | NOT NULL | 消息内容 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

### 关联关系图

```
users (1) ──── (1) candidate_profiles   [一对一: 候选人用户关联档案]
users (1) ──── (N) jobs                  [一对多: HR发布多个岗位]
users (1) ──── (N) applications          [一对多: 候选人投递多个岗位]
jobs  (1) ──── (N) applications          [一对多: 岗位收到多份投递]
users (1) ──── (N) chat_histories        [一对多: HR拥有多条对话记录]
```

### 建表SQL

```sql
CREATE DATABASE IF NOT EXISTS recruitment_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE recruitment_system;

CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role TINYINT NOT NULL COMMENT '1=HR, 2=候选人',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE candidate_profiles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    education VARCHAR(50) NOT NULL,
    school VARCHAR(100) NOT NULL,
    experience TEXT NOT NULL,
    skills VARCHAR(500) NOT NULL,
    resume_url VARCHAR(500) DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE jobs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    hr_id BIGINT NOT NULL,
    title VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    requirements TEXT NOT NULL,
    salary VARCHAR(50) DEFAULT '',
    location VARCHAR(100) DEFAULT '',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '1=上架, 2=下架',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (hr_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE applications (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    job_id BIGINT NOT NULL,
    candidate_id BIGINT NOT NULL,
    status TINYINT NOT NULL DEFAULT 1 COMMENT '1=已投递, 2=已查看, 3=通过, 4=拒绝',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_job_candidate (job_id, candidate_id),
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
    FOREIGN KEY (candidate_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE chat_histories (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    hr_id BIGINT NOT NULL,
    role VARCHAR(20) NOT NULL COMMENT 'user/assistant',
    content TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (hr_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```
