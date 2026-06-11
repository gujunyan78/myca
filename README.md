# 虚拟CA证书管理工具

轻量级 Web 管理工具，用于在本地生成自签名 CA 根证书，并基于该 CA 为任意域名（含泛域名）签发有效期 10 年的 SSL/TLS 证书。

## 功能特性

- 一键生成自签名 CA 根证书（RSA 2048，有效期 10 年）
- 为单域名和泛域名签发 SSL 证书（如 `www.example.com`、`*.example.com`）
- 证书/私钥/完整证书链 PEM 格式下载
- CA 公钥证书下载（私钥不暴露）
- 证书列表查看与管理
- 域名格式校验（前后端双重验证）
- 响应式 UI，兼容 PC 和手机浏览器

## 技术栈

| 组件 | 技术 |
|------|------|
| 后端 | Go 1.22+ / Gin |
| 数据库 | SQLite3 + GORM |
| 密码学 | Go 标准库 crypto/x509, crypto/rsa |
| 前端 | 原生 HTML5 + CSS3 + JavaScript |

## 项目结构

```
myca/
├── main.go                     # 入口
├── config/config.go            # 配置管理
├── internal/
│   ├── handler/                # HTTP 处理层
│   ├── service/                # 业务逻辑层
│   ├── repository/             # 数据访问层
│   ├── model/                  # 数据模型
│   └── crypto/                 # 证书生成与签发
├── web/templates/index.html    # HTML 模板
├── static/css/style.css        # 样式
├── static/js/app.js            # 前端交互
├── ca/                         # CA 证书存储（运行时生成）
├── certs/                      # 签发证书存储（运行时生成）
└── data.db                     # SQLite 数据库（运行时生成）
```

## 快速开始

### 编译运行

```bash
go build -o myca .
./myca
```

或直接运行：

```bash
go run main.go
```

启动后访问 http://localhost:8080

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 监听端口 | `8080` |
| `DB_PATH` | 数据库文件路径 | `data.db` |
| `CA_DIR` | CA 证书目录 | `ca` |
| `CERTS_DIR` | 签发证书目录 | `certs` |

示例：

```bash
PORT=9090 DB_PATH=/tmp/data.db ./myca
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/` | 主页面 |
| `GET` | `/api/ca/status` | 查询 CA 状态 |
| `POST` | `/api/ca/generate` | 生成 CA 根证书 |
| `GET` | `/api/ca/download` | 下载 CA 公钥证书 |
| `POST` | `/api/certificates` | 签发域名证书 |
| `GET` | `/api/certificates` | 证书列表 |
| `GET` | `/api/certificates/:id/download` | 下载证书 |
| `GET` | `/api/certificates/:id/key` | 下载私钥 |
| `GET` | `/api/certificates/:id/fullchain` | 下载完整证书链 |

### 签发证书示例

```bash
curl -X POST http://localhost:8080/api/certificates \
  -H "Content-Type: application/json" \
  -d '{"domain": "*.example.com"}'
```

### 验证证书

```bash
# 下载 CA 证书和域名证书
curl -o ca.crt http://localhost:8080/api/ca/download
curl -o cert.pem http://localhost:8080/api/certificates/1/download

# 验证签名链
openssl verify -CAfile ca.crt cert.pem

# 查看证书详情
openssl x509 -in cert.pem -text -noout
```

## 安全说明

- CA 私钥 (`ca/ca.key`) 仅保存在服务器文件系统，不通过任何 API 暴露
- 域名证书私钥可下载，适用于内网开发测试场景
- 本工具仅限可信内网使用，不暴露在公网
- 无用户认证，页面可直接访问

## 使用流程

1. 启动服务后访问 http://localhost:8080
2. 点击「生成 CA 根证书」
3. 下载 CA 公钥证书，导入操作系统或浏览器的受信任根证书颁发机构
4. 输入域名，点击「签发证书」
5. 下载证书/私钥/证书链，配置到 Web 服务器

## License
MIT

## Creator 
join_gu@sina.com with AI Model Deepseek-v4-pro
