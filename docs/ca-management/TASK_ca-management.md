# TASK - 虚拟CA证书管理工具

## 任务依赖图

```mermaid
graph TD
    T1["T1: 项目初始化<br/>go.mod + 目录结构"] --> T2["T2: 配置与数据库<br/>Config + DB Init"]
    T1 --> T3["T3: 数据模型<br/>Model定义"]
    T2 --> T4["T4: Repository层<br/>证书CRUD"]
    T3 --> T4
    T1 --> T5["T5: Crypto密码学层<br/>CA生成 + 证书签发"]
    T4 --> T6["T6: Service业务层<br/>CaService + CertService"]
    T5 --> T6
    T6 --> T7["T7: Handler处理层<br/>API路由 + 处理器"]
    T1 --> T8["T8: 前端页面<br/>HTML + CSS + JS"]
    T7 --> T9["T9: 主入口集成<br/>main.go + 路由注册"]
    T8 --> T9
    T9 --> T10["T10: 集成测试与验证"]
```

## 原子任务列表

### T1: 项目初始化
| 条目 | 内容 |
|------|------|
| **输入契约** | 无 |
| **输出契约** | `go.mod`, `go.sum`, 完整目录结构 |
| **实现约束** | Go 1.22+, module名 `myca`, 依赖: gin, gorm, glebarez/sqlite |
| **验收标准** | `go mod tidy` 成功，目录结构符合DESIGN文档 |

### T2: 配置与数据库
| 条目 | 内容 |
|------|------|
| **输入契约** | T1完成 |
| **输出契约** | `config/config.go`, `internal/repository/db.go` |
| **实现约束** | 端口环境变量PORT可配置, 默认8080; GORM + glebarez/sqlite纯Go驱动，WAL模式 |
| **验收标准** | 调用 `InitDB()` 返回可用*gorm.DB实例，data.db文件生成 |

### T3: 数据模型
| 条目 | 内容 |
|------|------|
| **输入契约** | T1完成 |
| **输出契约** | `internal/model/certificate.go` |
| **实现约束** | Certificate结构体 + CAInfo结构体，gorm标签完整，json标签完整 |
| **验收标准** | 结构体定义符合DESIGN文档，GORM AutoMigrate后可正确建表 |

### T4: Repository层
| 条目 | 内容 |
|------|------|
| **输入契约** | T2 + T3完成 |
| **输出契约** | `internal/repository/cert_repo.go` |
| **实现约束** | Create / FindAll / FindByID 三个方法 |
| **验收标准** | 单元测试可通过: 创建记录 → 查询全部 → 按ID查询 |

### T5: Crypto密码学层
| 条目 | 内容 |
|------|------|
| **输入契约** | T1完成 |
| **输出契约** | `internal/crypto/ca.go`, `internal/crypto/cert.go` |
| **实现约束** | RSA 2048, SHA256签名, 有效期10年(3650天), SAN扩展含DNS, CA:FALSE, PEM编码 |
| **验收标准** | 生成的证书可用 `openssl x509 -in ca.crt -text -noout` 正确解析 |

### T6: Service业务层
| 条目 | 内容 |
|------|------|
| **输入契约** | T4 + T5完成 |
| **输出契约** | `internal/service/ca_service.go`, `internal/service/cert_service.go` |
| **实现约束** | CaService: GetStatus/GenerateCA/GetCACertPath; CertService: Issue/ListAll/GetCert; 域名正则校验 |
| **验收标准** | 业务逻辑正确：CA不存在时签发返回错误，域名非法返回错误 |

### T7: Handler处理层
| 条目 | 内容 |
|------|------|
| **输入契约** | T6完成 |
| **输出契约** | `internal/handler/page_handler.go`, `ca_handler.go`, `cert_handler.go` |
| **实现约束** | 9个API端点，JSON响应，文件流下载(Content-Disposition: attachment)，错误处理 |
| **验收标准** | 所有API端点返回正确的HTTP状态码和响应格式 |

### T8: 前端页面
| 条目 | 内容 |
|------|------|
| **输入契约** | T1完成 |
| **输出契约** | `web/templates/index.html`, `static/css/style.css`, `static/js/app.js` |
| **实现约束** | 单页应用，CA管理区+证书签发区+证书列表区；现代简洁设计，深蓝主色调；域名输入实时校验；所有按钮状态正确切换 |
| **验收标准** | UI完整显示CA状态、签发表单、证书列表表格；按钮状态随CA状态动态切换 |

### T9: 主入口集成
| 条目 | 内容 |
|------|------|
| **输入契约** | T7 + T8完成 |
| **输出契约** | `main.go` |
| **实现约束** | 启动时创建目录+数据库迁移+注册路由+启动服务; 日志记录(slog) |
| **验收标准** | `go run main.go` 启动成功，访问 http://localhost:8080 显示主页 |

### T10: 集成测试与验证
| 条目 | 内容 |
|------|------|
| **输入契约** | T9完成 |
| **输出契约** | 验证通过的完整项目 |
| **实现约束** | 手动测试全部API + 前端交互 |
| **验收标准** | 全部功能验收标准通过，证书可被OpenSSL正确解析 |