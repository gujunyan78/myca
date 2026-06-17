# CONSENSUS - 虚拟CA证书管理工具

## 1. 最终需求描述

### 1.1 核心目标
构建一个基于 Go Gin 的轻量级 Web 管理工具，用于在本地生成自签名 CA 根证书，并基于该 CA 为任意域名（含泛域名）签发有效期10年的 SSL/TLS 网站证书。

### 1.2 功能清单
| 编号 | 功能 | 描述 |
|------|------|------|
| F1 | CA根证书生成 | 一键生成RSA 2048自签名CA根证书，有效期10年，Subject可自定义 |
| F2 | CA状态查询 | 查询CA是否存在，显示Subject、到期日等信息 |
| F3 | CA证书下载 | 下载CA公钥证书（ca.crt PEM格式），私钥不可下载 |
| F4 | 域名证书签发 | 基于CA签发SSL证书，支持单域名和泛域名，有效期10年 |
| F5 | 证书列表查看 | 表格展示所有已签发证书（ID、域名、签发时间、到期时间、序列号） |
| F6 | 证书下载 | 下载已签发证书的 cert.pem |
| F7 | 私钥下载 | 下载已签发证书的 key.pem |
| F8 | 完整证书链下载 | 下载 fullchain.pem（域名证书+CA证书） |
| F9 | 域名校验 | 前端+后端双重域名格式校验 |

## 2. 技术实现方案

### 2.1 技术栈确认
- **语言**：Go 1.22+
- **框架**：Gin v1.10
- **数据库**：SQLite3 + GORM（`gorm.io/gorm` + `gorm.io/driver/sqlite`，底层用 `github.com/glebarez/sqlite`，纯Go实现）
- **密码学**：Go标准库 `crypto/x509`, `crypto/rsa`, `crypto/rand`, `encoding/pem`
- **前端**：原生HTML5 + CSS3 + 原生JavaScript（Fetch API），单页应用模式
- **CSS框架**：无需外部框架，手写现代简洁CSS（参考Pico.css风格但自行实现）
- **静态文件**：文件系统加载（开发友好），可选embed

### 2.2 项目结构
```
myca/
├── main.go
├── go.mod / go.sum
├── config/
│   └── config.go
├── internal/
│   ├── handler/
│   │   ├── ca_handler.go
│   │   ├── cert_handler.go
│   │   └── page_handler.go
│   ├── service/
│   │   ├── ca_service.go
│   │   └── cert_service.go
│   ├── repository/
│   │   ├── db.go
│   │   └── cert_repo.go
│   ├── model/
│   │   └── certificate.go
│   └── crypto/
│       ├── ca.go
│       └── cert.go
├── web/
│   └── templates/
│       └── index.html
├── static/
│   ├── css/
│   │   └── style.css
│   └── js/
│       └── app.js
├── ca/          (运行时)
├── certs/       (运行时)
└── data.db      (运行时)
```

### 2.3 数据库设计
```sql
CREATE TABLE IF NOT EXISTS certificates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    domain TEXT NOT NULL,
    serial_number TEXT UNIQUE NOT NULL,
    issued_at DATETIME NOT NULL,
    expires_at DATETIME NOT NULL,
    cert_path TEXT NOT NULL,
    key_path TEXT NOT NULL,
    fullchain_path TEXT NOT NULL DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 2.4 API接口设计
| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/` | 主页面（HTML） |
| GET | `/api/ca/status` | 查询CA状态 |
| POST | `/api/ca/generate` | 生成CA根证书 |
| GET | `/api/ca/download` | 下载CA公钥证书 |
| POST | `/api/certificates` | 签发新证书 |
| GET | `/api/certificates` | 证书列表 |
| GET | `/api/certificates/:id/download` | 下载证书 |
| GET | `/api/certificates/:id/key` | 下载私钥 |
| GET | `/api/certificates/:id/fullchain` | 下载完整证书链 |

### 2.5 前端UI设计
单页应用，分为两个区域：
- **CA管理区**：状态指示器 + 生成按钮 + 下载按钮 + CA信息展示
- **证书管理区**：签发表单（域名输入+算法选择）+ 证书列表表格（含下载操作按钮）

### 2.6 安全约束
- CA私钥 (`ca.key`) 仅存在文件系统，永不通过API暴露
- 证书私钥可下载（开发测试场景）
- 仅限可信内网使用
- 无用户认证

## 3. 验收标准

### 3.1 功能验收
- [ ] CA根证书可成功生成，RSA 2048算法，有效期10年
- [ ] CA状态API返回正确状态信息
- [ ] CA公钥证书可下载（PEM格式）
- [ ] CA私钥无法通过任何API下载
- [ ] 可基于CA为单域名签发SSL证书（如 `www.example.com`）
- [ ] 可基于CA为泛域名签发SSL证书（如 `*.example.com`）
- [ ] 域名校验拒绝非法格式（IP、含特殊字符、通配符不在首位等）
- [ ] 已签发证书出现在列表中，字段完整
- [ ] 可下载证书PEM、私钥PEM、完整证书链PEM
- [ ] 下载文件可被OpenSSL等工具正确解析
- [ ] 前端UI完整可用，状态展示正确
- [ ] 无CA时签发操作被正确阻止

### 3.2 非功能验收
- [ ] 项目编译无错误
- [ ] 启动自动创建目录和数据库表
- [ ] 日志记录关键操作
- [ ] 代码分层清晰（handler/service/repository/crypto）
- [ ] 错误处理完善，API返回有意义错误信息

## 4. 任务边界
- **包含**：完整后端API + 完整前端UI + 数据库 + 文件存储
- **不包含**：用户认证、证书吊销、证书删除、ACME协议、Docker部署配置