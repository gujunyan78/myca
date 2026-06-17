# DESIGN - 虚拟CA证书管理工具

## 1. 系统架构

### 1.1 整体架构图

```mermaid
graph TB
    subgraph "浏览器"
        UI[单页HTML/CSS/JS<br/>SPA风格]
    end

    subgraph "Gin Web Server :8080"
        Router[Gin Router]
        StaticFS[静态文件服务<br/>/static/*]
        PageH[PageHandler<br/>GET /]
        CaH[CAHandler<br/>/api/ca/*]
        CertH[CertHandler<br/>/api/certificates/*]
    end

    subgraph "业务层 Service"
        CaSvc[CaService]
        CertSvc[CertService]
    end

    subgraph "密码学层 Crypto"
        CaGen[CA Generator<br/>生成自签名根证书]
        CertGen[Cert Generator<br/>签发域名证书]
    end

    subgraph "数据层 Repository"
        CertRepo[CertificateRepository<br/>CRUD操作]
        DB[(SQLite<br/>data.db)]
    end

    subgraph "文件系统"
        CADir[ca/<br/>ca.key + ca.crt]
        CertsDir[certs/{id}/<br/>cert.pem + key.pem<br/>+ fullchain.pem]
    end

    UI -->|HTTP| Router
    Router --> StaticFS
    Router --> PageH
    Router --> CaH
    Router --> CertH
    CaH --> CaSvc
    CertH --> CertSvc
    CaSvc --> CaGen
    CaSvc --> CertRepo
    CertSvc --> CertGen
    CertSvc --> CertRepo
    CaGen --> CADir
    CertGen --> CertsDir
    CaGen -.->|读取CA| CADir
    CertGen -.->|读取CA| CADir
    CertRepo --> DB
```

### 1.2 分层架构

```
┌──────────────────────────────────────┐
│           前端展示层 (UI)             │
│  HTML模板 + CSS样式 + JS交互逻辑      │
├──────────────────────────────────────┤
│         HTTP处理层 (Handler)          │
│  路由注册 / 请求解析 / 响应封装       │
├──────────────────────────────────────┤
│          业务逻辑层 (Service)         │
│  CA管理逻辑 / 证书签发逻辑            │
├──────────────────────────────────────┤
│  密码学层 (Crypto)   │ 数据访问层     │
│  x509证书生成       │ (Repository)   │
│  RSA密钥对生成      │ GORM CRUD      │
└─────────────────────┴────────────────┘
```

## 2. 模块设计

### 2.1 配置模块 (config/config.go)
```go
type Config struct {
    Port     string // 监听端口，默认8080，环境变量PORT可覆盖
    CADir    string // CA证书目录，默认"ca"
    CertsDir string // 签发证书目录，默认"certs"
    DBPath   string // 数据库路径，默认"data.db"
}
```

### 2.2 数据模型 (internal/model/certificate.go)
```go
type Certificate struct {
    ID             uint      `gorm:"primaryKey" json:"id"`
    Domain         string    `gorm:"not null" json:"domain"`
    SerialNumber   string    `gorm:"unique;not null" json:"serial_number"`
    IssuedAt       time.Time `gorm:"not null" json:"issued_at"`
    ExpiresAt      time.Time `gorm:"not null" json:"expires_at"`
    CertPath       string    `gorm:"not null" json:"cert_path"`
    KeyPath        string    `gorm:"not null" json:"key_path"`
    FullchainPath  string    `gorm:"not null;default:''" json:"fullchain_path"`
    CreatedAt      time.Time `json:"created_at"`
}

type CAInfo struct {
    Exists  bool   `json:"exists"`
    Subject string `json:"subject"`
    Expires string `json:"expires"`
    Issuer  string `json:"issuer"`
}
```

### 2.3 Repository层 (internal/repository/)
```go
// db.go - 数据库初始化
func InitDB(path string) (*gorm.DB, error)

// cert_repo.go - 证书数据访问
type CertificateRepository struct { db *gorm.DB }
func (r *CertificateRepository) Create(cert *model.Certificate) error
func (r *CertificateRepository) FindAll() ([]model.Certificate, error)
func (r *CertificateRepository) FindByID(id uint) (*model.Certificate, error)
```

### 2.4 Crypto层 (internal/crypto/)
```go
// ca.go - CA根证书生成
func GenerateCA(subject *pkix.Name, keyDir string) (*x509.Certificate, crypto.PrivateKey, error)
func LoadCA(keyDir string) (*x509.Certificate, crypto.PrivateKey, error)

// cert.go - 域名证书签发
func IssueCertificate(caCert *x509.Certificate, caKey crypto.PrivateKey, 
    domain string, outputDir string, certID uint) (*x509.Certificate, crypto.PrivateKey, error)
```

### 2.5 Service层 (internal/service/)
```go
// ca_service.go
type CaService struct { repo *repository.CertificateRepository }
func (s *CaService) GetStatus() (*model.CAInfo, error)
func (s *CaService) GenerateCA(subject *pkix.Name) error
func (s *CaService) GetCACertPath() (string, error)

// cert_service.go
type CertService struct { repo *repository.CertificateRepository }
func (s *CertService) Issue(domain string) (*model.Certificate, error)
func (s *CertService) ListAll() ([]model.Certificate, error)
func (s *CertService) GetCert(id uint) (*model.Certificate, error)
```

### 2.6 Handler层 (internal/handler/)
```go
// page_handler.go
func (h *PageHandler) Index(c *gin.Context) // 渲染主页HTML

// ca_handler.go  
func (h *CAHandler) Status(c *gin.Context)     // GET /api/ca/status
func (h *CAHandler) Generate(c *gin.Context)   // POST /api/ca/generate
func (h *CAHandler) Download(c *gin.Context)   // GET /api/ca/download

// cert_handler.go
func (h *CertHandler) Issue(c *gin.Context)      // POST /api/certificates
func (h *CertHandler) List(c *gin.Context)       // GET /api/certificates
func (h *CertHandler) DownloadCert(c *gin.Context)   // GET /api/certificates/:id/download
func (h *CertHandler) DownloadKey(c *gin.Context)    // GET /api/certificates/:id/key
func (h *CertHandler) DownloadFullchain(c *gin.Context) // GET /api/certificates/:id/fullchain
```

## 3. 数据流设计

### 3.1 CA生成流程
```mermaid
sequenceDiagram
    participant U as 用户
    participant H as CAHandler
    participant S as CaService
    participant C as Crypto
    participant FS as 文件系统
    participant DB as SQLite

    U->>H: POST /api/ca/generate
    H->>S: GenerateCA(subject)
    S->>FS: 检查ca/目录是否存在
    alt CA已存在
        S-->>H: 返回错误
        H-->>U: 400 CA already exists
    else CA不存在
        S->>C: GenerateCA(subject)
        C->>C: 生成RSA 2048密钥对
        C->>C: 创建x509自签名证书模板
        C->>C: 签名证书
        C->>FS: 保存ca.key, ca.crt
        C-->>S: 返回证书+私钥
        S-->>H: 成功
        H-->>U: 200 {message, download_url}
    end
```

### 3.2 证书签发流程
```mermaid
sequenceDiagram
    participant U as 用户
    participant H as CertHandler
    participant S as CertService
    participant C as Crypto
    participant R as Repository
    participant FS as 文件系统
    participant DB as SQLite

    U->>H: POST /api/certificates {"domain":"*.example.com"}
    H->>H: 验证域名格式
    alt 域名不合法
        H-->>U: 400 Invalid domain
    else 域名合法
        H->>S: Issue(domain)
        S->>FS: LoadCA() 加载CA证书和私钥
        alt CA不存在
            S-->>H: 错误
            H-->>U: 400 CA not found
        else CA存在
            S->>C: IssueCertificate(ca, key, domain)
            C->>C: 生成RSA 2048密钥对
            C->>C: 创建x509证书模板(含SAN)
            C->>C: 用CA签名证书
            C->>FS: 保存cert.pem, key.pem, fullchain.pem
            C-->>S: 返回证书信息
            S->>R: Create(certificate) 写入数据库
            R->>DB: INSERT INTO certificates
            S-->>H: 返回证书记录
            H-->>U: 201 证书信息JSON
        end
    end
```

## 4. 前端设计

### 4.1 页面布局
```
┌──────────────────────────────────────────────┐
│  🔒 虚拟CA证书管理工具                       │
├──────────────────────────────────────────────┤
│  ┌─ CA根证书管理 ──────────────────────────┐ │
│  │ 状态: ● 已生成 / ○ 未生成             │ │
│  │ Subject: CN=Virtual CA, O=Internal...   │ │
│  │ 到期日: 2036-06-11                      │ │
│  │ [生成CA根证书] [下载CA公钥证书]         │ │
│  └──────────────────────────────────────────┘ │
│                                              │
│  ┌─ 域名证书签发 ──────────────────────────┐ │
│  │ 域名: [________________] [签发证书]     │ │
│  │ 提示: 支持单域名和泛域名(*.example.com) │ │
│  └──────────────────────────────────────────┘ │
│                                              │
│  ┌─ 已签发证书列表 ────────────────────────┐ │
│  │ ID │ 域名 │ 签发时间 │ 到期时间 │ 操作  │ │
│  │  1 │ *.example.com │ ... │ ... │ [↓证书][↓私钥][↓证书链] │ │
│  │  2 │ www.test.com  │ ... │ ... │ [↓证书][↓私钥][↓证书链] │ │
│  └──────────────────────────────────────────┘ │
└──────────────────────────────────────────────┘
```

### 4.2 前端交互逻辑 (static/js/app.js)
```javascript
// 页面加载时：
//   1. GET /api/ca/status → 更新CA状态区域
//   2. GET /api/certificates → 渲染证书列表

// 生成CA按钮 → POST /api/ca/generate → 刷新状态
// 签发证书按钮 → POST /api/certificates → 刷新列表
// 下载按钮 → 触发文件下载（创建隐藏a标签或window.open）
```

### 4.3 CSS设计风格
- 配色：深蓝色主色调 (#2563eb)，白色背景，灰色边框
- 卡片式布局：圆角阴影卡片区分功能区域
- 状态指示器：绿色圆点(已生成) / 灰色圆点(未生成)
- 表格：条纹行，hover高亮
- 按钮：主按钮蓝色，次按钮灰色，下载按钮绿色
- 响应式：max-width 960px居中，适配移动端

## 5. 异常处理策略

| 场景 | HTTP状态码 | 响应 |
|------|-----------|------|
| CA已存在再次生成 | 400 | `{"error": "CA certificate already exists"}` |
| CA不存在时签发 | 400 | `{"error": "CA certificate not found, please generate CA first"}` |
| 域名格式非法 | 400 | `{"error": "invalid domain format"}` |
| 证书ID不存在 | 404 | `{"error": "certificate not found"}` |
| CA证书文件丢失 | 500 | `{"error": "CA certificate file missing, please regenerate CA"}` |
| 数据库错误 | 500 | `{"error": "internal server error"}` |
| 文件写入失败 | 500 | `{"error": "failed to save certificate files"}` |

## 6. 目录与文件初始化

启动时自动执行：
1. 创建 `ca/` 目录（如不存在）
2. 创建 `certs/` 目录（如不存在）
3. 数据库AutoMigrate（自动建表）
4. 加载静态文件路由
5. 启动HTTP监听