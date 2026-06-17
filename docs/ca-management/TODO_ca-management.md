# TODO - 虚拟CA证书管理工具

## 待办事项

### 1. 启动运行
```bash
cd /home/gjy/project/myca
go run main.go
# 或编译后运行
go build -o myca . && ./myca
```
访问 http://localhost:8080

### 2. 端口配置（可选）
```bash
PORT=9090 go run main.go   # 自定义端口
```

### 3. .gitignore 配置（建议）
需确保以下内容不被提交到Git：
```
/data.db
/ca/
/certs/
/myca          # 编译产物
```

### 4. 可选扩展（非必须，按需实现）
- CA Subject字段自定义（当前固定为 Virtual CA / Internal / CN）
- 证书删除功能（需同步删除文件和数据库记录）
- 密钥算法可选 ECDSA P-256
- 私钥下载加密保护（密码加密PKCS#8）
- 静态文件 embed 内嵌编译（单文件部署）
- Docker 部署配置
- 单元测试

### 5. 注意事项
- CA私钥 (`ca/ca.key`) 不可对外暴露，保持文件权限 600
- 证书私钥可下载，适用于内网开发测试场景
- 如需重新生成CA，需手动删除 `ca/` 目录
- 数据库文件 `data.db` 包含所有证书记录