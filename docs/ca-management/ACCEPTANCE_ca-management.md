# ACCEPTANCE - 虚拟CA证书管理工具

## 功能验收

| 验收项 | 状态 | 说明 |
|--------|------|------|
| CA根证书生成，RSA 2048，有效期10年 | PASS | `openssl x509` 验证通过 |
| CA状态API返回正确信息 | PASS | exists/subject/expires/issuer 字段完整 |
| CA公钥证书可下载（PEM格式） | PASS | Content-Disposition: attachment, PEM format |
| CA私钥不通过API暴露 | PASS | 后端未暴露ca.key下载端点 |
| 单域名签发SSL证书 | PASS | `www.test.com` 签发成功 |
| 泛域名签发SSL证书 | PASS | `*.example.com` 签发成功 |
| 域名校验拒绝非法格式 | PASS | `not valid!!` 返回400错误 |
| 已签发证书出现在列表中 | PASS | JSON数组包含所有记录，字段完整 |
| 下载证书PEM | PASS | `openssl x509` 可解析 |
| 下载私钥PEM | PASS | RSA PRIVATE KEY格式正确 |
| 下载fullchain.pem | PASS | 包含2个证书（域名cert + CA cert） |
| OpenSSL验证签名链 | PASS | `openssl verify -CAfile ca.crt cert.pem` → OK |
| 前端HTML页面正常 | PASS | HTML模板正确渲染 |
| 重复生成CA被拒绝 | PASS | 返回400错误 |
| SAN扩展包含DNS | PASS | `openssl x509 -text` 显示DNS条目 |
| 证书标记CA:FALSE | PASS | `openssl x509 -text` 显示CA:FALSE |

## 非功能验收

| 验收项 | 状态 | 说明 |
|--------|------|------|
| 项目编译无错误 | PASS | `go build -o myca .` 成功 |
| 启动自动创建目录 | PASS | main.go确保ca/和certs/目录存在 |
| 启动自动建表 | PASS | GORM AutoMigrate 自动创建 certificates 表 |
| 日志记录关键操作 | PASS | slog记录数据库初始化、CA生成、证书签发 |
| 代码分层清晰 | PASS | handler/service/repository/crypto 四层架构 |
| 错误处理完善 | PASS | 各层均返回有意义错误信息 |
| SQLite WAL模式 | PASS | PRAGMA journal_mode=WAL |
| UTC时区统一 | PASS | 所有时间使用UTC |

## API接口验证

| 方法 | 路径 | 状态 |
|------|------|------|
| GET | `/` | PASS - HTML页面 |
| GET | `/api/ca/status` | PASS - JSON状态 |
| POST | `/api/ca/generate` | PASS - 生成CA |
| GET | `/api/ca/download` | PASS - 下载ca.crt |
| POST | `/api/certificates` | PASS - 签发证书 |
| GET | `/api/certificates` | PASS - 证书列表 |
| GET | `/api/certificates/:id/download` | PASS - 下载证书 |
| GET | `/api/certificates/:id/key` | PASS - 下载私钥 |
| GET | `/api/certificates/:id/fullchain` | PASS - 下载证书链 |