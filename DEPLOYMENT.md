# CentOS 服务器部署文档

本文档详细说明如何在 CentOS 服务器上部署视频管理系统。

## 目录

- [系统要求](#系统要求)
- [环境准备](#环境准备)
- [数据库配置](#数据库配置)
- [后端部署](#后端部署)
- [前端部署](#前端部署)
- [Nginx 配置](#nginx-配置)
- [服务管理](#服务管理)
- [防火墙配置](#防火墙配置)
- [常见问题排查](#常见问题排查)

## 重要提示

⚠️ **编译和构建必须在 Linux 服务器上完成**：
- ✅ 后端：在 Linux 服务器上使用 `go build` 编译
- ✅ 前端：在 Linux 服务器上使用 `npm run build` 打包
- ❌ 不要上传 Windows 编译的文件到 Linux 服务器
- ❌ 不要上传本地构建的 `dist` 目录（在服务器上构建）

---

## 系统要求

### 最低配置
- **操作系统**: CentOS 7/8/9
- **CPU**: 2 核
- **内存**: 4GB RAM
- **磁盘**: 50GB 可用空间（根据视频文件数量调整）
- **网络**: 公网 IP 或内网访问

### 软件要求
- Go 1.21 或更高版本
- Node.js 18.x 或更高版本
- MySQL 8.0 或更高版本
- Nginx（用于反向代理和静态文件服务）

---

## 环境准备

### 1. 更新系统

```bash
# CentOS 7
sudo yum update -y

# CentOS 8/9
sudo dnf update -y
```

### 2. 安装基础工具

```bash
# CentOS 7
sudo yum install -y wget curl git vim

# CentOS 8/9
sudo dnf install -y wget curl git vim
```

### 3. 安装 Go 1.21+

```bash
# 下载 Go
cd /tmp
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# 解压到 /usr/local
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# 配置环境变量（对所有用户生效）
sudo tee -a /etc/profile << 'EOF'

# Go 环境变量
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export GOROOT=/usr/local/go
EOF

# 使环境变量立即生效（当前会话）
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export GOROOT=/usr/local/go

# 或者重新加载配置文件
source /etc/profile

# 验证安装
go version
# 应该显示: go version go1.21.6 linux/amd64

# 如果还是找不到，检查路径
which go
# 应该显示: /usr/local/go/bin/go

# 如果 which go 没有输出，手动添加路径
export PATH=$PATH:/usr/local/go/bin
go version
```

**如果安装后仍然提示 "未找到 Go"**：

1. **检查 Go 是否已安装**：
```bash
ls -la /usr/local/go/bin/go
# 如果文件存在，说明已安装
```

2. **手动添加 PATH**：
```bash
# 临时添加（当前终端会话有效）
export PATH=$PATH:/usr/local/go/bin

# 永久添加（所有用户）
echo 'export PATH=$PATH:/usr/local/go/bin' | sudo tee -a /etc/profile
source /etc/profile
```

3. **验证环境变量**：
```bash
echo $PATH
# 应该包含 /usr/local/go/bin

# 检查 Go 路径
ls -la /usr/local/go/bin/go
```

4. **如果使用非 root 用户**：
```bash
# 添加到用户自己的 .bashrc
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
echo 'export GOROOT=/usr/local/go' >> ~/.bashrc
source ~/.bashrc
```

5. **重新登录或重启终端**：
```bash
# 退出 SSH 会话，重新登录
exit
# 然后重新 SSH 连接
```

### 4. 安装 Node.js 18+

```bash
# 使用 NodeSource 仓库安装 Node.js 18
curl -fsSL https://rpm.nodesource.com/setup_18.x | sudo bash -

# CentOS 7
sudo yum install -y nodejs

# CentOS 8/9
sudo dnf install -y nodejs

# 验证安装
node --version
npm --version
```

### 5. 安装 MySQL 8.0

```bash
# 下载 MySQL Yum 仓库
wget https://dev.mysql.com/get/mysql80-community-release-el7-3.noarch.rpm

# CentOS 8/9 使用
# wget https://dev.mysql.com/get/mysql80-community-release-el8-1.noarch.rpm

# 安装仓库
sudo rpm -ivh mysql80-community-release-el7-3.noarch.rpm

# 安装 MySQL
sudo yum install -y mysql-server

# 启动 MySQL
sudo systemctl start mysqld
sudo systemctl enable mysqld

# 获取临时 root 密码
sudo grep 'temporary password' /var/log/mysqld.log

# 安全配置（可选，但推荐）
sudo mysql_secure_installation
```

### 6. 安装 Nginx

```bash
# CentOS 7
sudo yum install -y epel-release
sudo yum install -y nginx

# CentOS 8/9
sudo dnf install -y nginx

# 启动 Nginx
sudo systemctl start nginx
sudo systemctl enable nginx
```

---

## 数据库配置

### 1. 创建数据库和用户

```bash
# 登录 MySQL
mysql -u root -p

# 在 MySQL 中执行以下命令
CREATE DATABASE videos CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

CREATE USER 'videos'@'localhost' IDENTIFIED BY 'your_secure_password_here';
GRANT ALL PRIVILEGES ON videos.* TO 'videos'@'localhost';
FLUSH PRIVILEGES;

EXIT;
```

**重要**: 请将 `your_secure_password_here` 替换为强密码。

### 2. 验证数据库连接

```bash
mysql -u videos -p videos
# 输入密码，如果成功进入 MySQL 提示符，说明配置正确
EXIT;
```

---

## 后端部署

### 1. 创建应用目录

```bash
# 创建应用目录
sudo mkdir -p /opt/video-system
sudo chown $USER:$USER /opt/video-system
cd /opt/video-system
```

### 2. 上传项目文件

使用以下方式之一上传项目：

**方式一：使用 Git（推荐）**

```bash
# 克隆项目（如果有 Git 仓库）
git clone <your-repo-url> /opt/video-system

# 或者
cd /opt/video-system
git clone <your-repo-url> .
```

**方式二：使用 SCP**

```bash
# 在本地机器执行（只上传源代码，不要上传编译后的文件）
scp -r /path/to/video-system/* root@your-server-ip:/opt/video-system/

# 或者排除编译文件和 node_modules
scp -r --exclude='backend/video-system' --exclude='backend/video-system.exe' \
    --exclude='frontend/node_modules' --exclude='frontend/dist' \
    /path/to/video-system/* root@your-server-ip:/opt/video-system/
```

**方式三：使用 FTP/SFTP**

使用 FileZilla 或其他 FTP 工具上传项目文件。

**重要提示**：
- ✅ **上传源代码**：上传 `backend/` 和 `frontend/` 的源代码
- ❌ **不要上传编译文件**：不要上传 `backend/video-system` 或 `backend/video-system.exe`
- ❌ **不要上传 node_modules**：不要上传 `frontend/node_modules`（太大，在服务器上安装）
- ❌ **不要上传 dist**：不要上传 `frontend/dist`（在服务器上构建）
- ✅ **在服务器上编译和构建**：所有编译和构建都在 Linux 服务器上完成

### 3. 配置后端环境变量

```bash
cd /opt/video-system/backend

# 创建 .env 文件
cat > .env << EOF
DB_HOST=localhost
DB_PORT=3306
DB_USER=videos
DB_PASSWORD=your_secure_password_here
DB_NAME=videos
JWT_SECRET=your_jwt_secret_key_change_this_in_production
SERVER_PORT=8080
UPLOAD_DIR=./uploads
PUSHPLUS_TOKEN=
EOF

# 编辑配置文件（使用 vim 或其他编辑器）
vim .env
```

**重要配置说明**:
- `DB_PASSWORD`: 与 MySQL 中创建的用户密码一致
- `JWT_SECRET`: 用于 JWT token 签名的密钥，请使用强随机字符串
- `SERVER_PORT`: 后端服务端口（默认 8080）
- `UPLOAD_DIR`: 视频文件上传目录（相对路径或绝对路径）

### 4. 创建上传目录

```bash
# 创建上传目录
mkdir -p /opt/video-system/backend/uploads
mkdir -p /opt/video-system/backend/uploads/qr-codes

# 设置权限
chmod 755 /opt/video-system/backend/uploads
chmod 755 /opt/video-system/backend/uploads/qr-codes
```

### 5. 编译后端（静态编译）

**重要**: 必须在 **CentOS 服务器**上编译，不要上传 Windows 编译的文件。

```bash
cd /opt/video-system/backend

# 下载依赖
go mod download

# 静态编译（推荐：生成独立可执行文件，不依赖系统库）
# CGO_ENABLED=0 禁用 CGO，生成纯 Go 二进制文件
# GOOS=linux 目标系统为 Linux
# GOARCH=amd64 目标架构为 64 位
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o video-system main.go

# 或者如果当前就在 CentOS 上，可以直接编译（也会生成 Linux 版本）
go build -o video-system main.go

# 设置执行权限
chmod +x video-system

# 验证编译结果
ls -lh video-system
# 应该显示文件大小（通常几 MB 到几十 MB）

file video-system
# 应该显示: ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked

# 检查是否为静态链接（可选）
ldd video-system
# 如果显示 "not a dynamic executable" 或 "statically linked"，说明是静态编译

# 测试运行（前台运行，用于测试）
./video-system

# 如果看到以下输出说明编译成功：
# - "Database connected successfully"
# - "Starting database migration..."
# - "Database migration completed successfully!"
# 按 Ctrl+C 停止
```

**静态编译的优势**：
- ✅ 生成独立的可执行文件，不依赖系统 C 库
- ✅ 可以在不同版本的 CentOS 之间移植
- ✅ 部署简单，只需要一个可执行文件
- ✅ 减少依赖问题

**编译参数说明**：
- `CGO_ENABLED=0`: 禁用 CGO，生成纯 Go 二进制文件（静态链接）
- `GOOS=linux`: 目标操作系统为 Linux
- `GOARCH=amd64`: 目标架构为 64 位 x86
- `-o video-system`: 输出文件名为 `video-system`

**如果出现 "无法执行二进制文件: 可执行文件格式错误"**：

1. **检查文件类型**：
```bash
file video-system
# 应该显示: ELF 64-bit LSB executable, x86-64
# 如果显示其他格式（如 PE32），说明文件是在 Windows 上编译的
```

2. **检查文件架构**：
```bash
uname -m  # 查看系统架构
# 应该显示: x86_64

# 检查文件架构
readelf -h video-system | grep Machine
# 应该显示: Machine: Advanced Micro Devices X86-64
```

3. **解决方案**：
   - **删除错误文件**：`rm video-system`
   - **在 Linux 服务器上重新编译**（不要上传 Windows 编译的文件）
   - **确保在正确的目录**：`cd /opt/video-system/backend`
   - **重新编译**：`go build -o video-system main.go`
   - **设置权限**：`chmod +x video-system`

4. **如果必须从 Windows 上传**：
   - 使用二进制模式上传（FTP/SFTP）
   - 上传后检查文件：`file video-system`
   - 如果格式不对，必须在 Linux 服务器上重新编译

### 6. 测试运行

```bash
cd /opt/video-system/backend

# 运行程序（前台运行，用于测试）
./video-system

# 如果看到 "Database connected successfully" 和 "Starting database migration..." 说明配置正确
# 按 Ctrl+C 停止
```

### 7. 创建 Systemd 服务

```bash
# 创建服务文件
sudo vim /etc/systemd/system/video-system.service
```

添加以下内容：

```ini
[Unit]
Description=Video System Backend Service
After=network.target mysql.service

[Service]
Type=simple
User=root
WorkingDirectory=/opt/video-system/backend
ExecStart=/opt/video-system/backend/video-system
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

# 环境变量（如果不想使用 .env 文件）
# Environment="DB_HOST=localhost"
# Environment="DB_PORT=3306"
# Environment="DB_USER=videos"
# Environment="DB_PASSWORD=your_secure_password_here"
# Environment="DB_NAME=videos"
# Environment="JWT_SECRET=your_jwt_secret_key"
# Environment="SERVER_PORT=8080"
# Environment="UPLOAD_DIR=./uploads"

[Install]
WantedBy=multi-user.target
```

**注意**: 如果使用非 root 用户运行，请修改 `User` 字段。

### 8. 启动后端服务

```bash
# 重新加载 systemd
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start video-system

# 设置开机自启
sudo systemctl enable video-system

# 查看状态
sudo systemctl status video-system

# 查看日志
sudo journalctl -u video-system -f
```

---

## 前端部署

### 1. 进入前端目录

```bash
cd /opt/video-system/frontend
```

### 2. 安装依赖

```bash
# 安装 npm 依赖
npm install

# 如果安装速度慢，可以使用国内镜像
npm config set registry https://registry.npmmirror.com
npm install
```

### 3. 配置 API 地址

检查 `frontend/src/api/index.ts` 中的 `baseURL`：

```typescript
const api = axios.create({
  baseURL: '/api',  // 如果使用 Nginx 反向代理，保持为 '/api'
  timeout: 10000,
})
```

如果后端和前端不在同一服务器，需要修改为后端地址：
```typescript
baseURL: 'http://your-backend-ip:8080/api'
```

### 4. 构建前端

```bash
cd /opt/video-system/frontend

# 构建生产版本
npm run build

# 构建完成后，dist 目录包含所有静态文件
ls -la dist/
```

### 5. 配置 Nginx 服务前端

**推荐方式：使用项目提供的配置文件**

项目根目录提供了完整的 Nginx 配置文件 `nginx.conf`，包含详细的注释和优化配置。

```bash
# 复制配置文件到 Nginx 配置目录
sudo cp nginx.conf /etc/nginx/conf.d/video-system.conf

# 编辑配置文件，修改关键参数
sudo vim /etc/nginx/conf.d/video-system.conf
```

**必须修改的参数：**

1. **server_name**: 替换为您的域名或 IP 地址
   ```nginx
   server_name 192.168.1.100;  # 或 your-domain.com
   ```

2. **前端静态文件路径**: 确认前端构建后的 dist 目录路径
   ```nginx
   root /opt/video-system/frontend/dist;
   ```

3. **上传文件路径**: 确认后端上传文件目录路径
   ```nginx
   alias /opt/video-system/backend/uploads;
   ```

**配置文件说明：**

- ✅ 前端静态文件服务（支持 Vue Router history 模式）
- ✅ API 反向代理到后端（`/api` → `http://127.0.0.1:8080`）
- ✅ 上传文件静态访问（`/uploads`）
- ✅ 静态资源缓存优化
- ✅ 大文件上传支持（500MB）
- ✅ 日志配置
- ✅ HTTPS 配置模板（可选）

**详细配置说明请参考：** `NGINX_CONFIG.md`

**手动配置方式（如果不想使用提供的配置文件）：**

```bash
# 创建 Nginx 配置
sudo vim /etc/nginx/conf.d/video-system.conf
```

添加以下基本配置：

```nginx
server {
    listen 80;
    server_name your-domain.com;  # 替换为您的域名或 IP

    # 前端静态文件
    root /opt/video-system/frontend/dist;
    index index.html;
    
    # 客户端最大上传文件大小
    client_max_body_size 500M;

    # 前端路由（Vue Router history 模式）
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API 反向代理到后端
    location /api {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        
        # 超时设置
        proxy_connect_timeout 300s;
        proxy_send_timeout 300s;
        proxy_read_timeout 300s;
    }

    # 上传文件访问
    location /uploads {
        alias /opt/video-system/backend/uploads;
        expires 30d;
        add_header Cache-Control "public";
    }

    # 日志
    access_log /var/log/nginx/video-system-access.log;
    error_log /var/log/nginx/video-system-error.log;
}
```

### 6. 测试并重启 Nginx

```bash
# 测试配置
sudo nginx -t

# 如果测试通过，重启 Nginx
sudo systemctl restart nginx

# 查看状态
sudo systemctl status nginx
```

---

## 服务管理

### 后端服务管理

```bash
# 启动服务
sudo systemctl start video-system

# 停止服务
sudo systemctl stop video-system

# 重启服务
sudo systemctl restart video-system

# 查看状态
sudo systemctl status video-system

# 查看日志
sudo journalctl -u video-system -f
sudo journalctl -u video-system -n 100  # 查看最近 100 条日志

# 禁用开机自启
sudo systemctl disable video-system

# 启用开机自启
sudo systemctl enable video-system
```

### Nginx 服务管理

```bash
# 启动
sudo systemctl start nginx

# 停止
sudo systemctl stop nginx

# 重启
sudo systemctl restart nginx

# 重载配置（不中断服务）
sudo systemctl reload nginx

# 查看状态
sudo systemctl status nginx
```

### MySQL 服务管理

```bash
# 启动
sudo systemctl start mysqld

# 停止
sudo systemctl stop mysqld

# 重启
sudo systemctl restart mysqld

# 查看状态
sudo systemctl status mysqld
```

---

## 防火墙配置

### CentOS 7 (firewalld)

```bash
# 查看防火墙状态
sudo firewall-cmd --state

# 开放 HTTP 端口
sudo firewall-cmd --permanent --add-service=http

# 开放 HTTPS 端口（如果使用 SSL）
sudo firewall-cmd --permanent --add-service=https

# 开放后端端口（如果直接访问，不推荐）
# sudo firewall-cmd --permanent --add-port=8080/tcp

# 重新加载防火墙
sudo firewall-cmd --reload

# 查看开放的端口
sudo firewall-cmd --list-all
```

### CentOS 8/9 (firewalld)

```bash
# 同上
sudo firewall-cmd --permanent --add-service=http
sudo firewall-cmd --permanent --add-service=https
sudo firewall-cmd --reload
```

### 如果使用 iptables

```bash
# 开放 HTTP
sudo iptables -A INPUT -p tcp --dport 80 -j ACCEPT

# 开放 HTTPS
sudo iptables -A INPUT -p tcp --dport 443 -j ACCEPT

# 保存规则（CentOS 7）
sudo service iptables save

# 或使用 iptables-persistent
sudo apt-get install iptables-persistent  # 如果可用
```

---

## SSL/HTTPS 配置（可选但推荐）

### 使用 Let's Encrypt 免费证书

```bash
# 安装 Certbot
sudo yum install -y certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com

# 自动续期测试
sudo certbot renew --dry-run
```

证书会自动配置到 Nginx，并设置自动续期。

---

## 常见问题排查

### 1. 后端无法启动

**问题**: 服务启动失败

**排查步骤**:

```bash
# 查看服务状态
sudo systemctl status video-system

# 查看详细日志
sudo journalctl -u video-system -n 50

# 检查端口是否被占用
sudo netstat -tlnp | grep 8080
# 或
sudo ss -tlnp | grep 8080

# 检查配置文件
cd /opt/video-system/backend
cat .env

# 手动运行测试
./video-system
```

**常见原因**:
- 数据库连接失败：检查 `.env` 中的数据库配置
- 端口被占用：修改 `SERVER_PORT` 或停止占用端口的程序
- 权限问题：检查文件权限和目录权限

### 3. 数据库连接失败

**问题**: `Error 1045: Access denied`

**解决方案**:

```bash
# 检查 MySQL 用户和权限
mysql -u root -p
SELECT user, host FROM mysql.user WHERE user='videos';
SHOW GRANTS FOR 'videos'@'localhost';

# 重新授权
GRANT ALL PRIVILEGES ON videos.* TO 'videos'@'localhost';
FLUSH PRIVILEGES;
```

### 4. 前端无法访问后端 API

**问题**: 前端页面显示网络错误

**排查步骤**:

```bash
# 检查后端服务是否运行
sudo systemctl status video-system

# 检查后端端口
curl http://localhost:8080/api/profile
# 需要先登录获取 token

# 检查 Nginx 配置
sudo nginx -t
sudo tail -f /var/log/nginx/video-system-error.log

# 检查浏览器控制台错误
# 打开浏览器开发者工具（F12）查看 Network 标签
```

### 5. 文件上传失败

**问题**: 上传视频文件失败

**排查步骤**:

```bash
# 检查上传目录权限
ls -la /opt/video-system/backend/uploads
sudo chmod 755 /opt/video-system/backend/uploads
sudo chown -R root:root /opt/video-system/backend/uploads

# 检查磁盘空间
df -h

# 检查 Nginx 上传大小限制
# 编辑 /etc/nginx/nginx.conf，添加：
# client_max_body_size 500M;
sudo systemctl reload nginx
```

### 6. 静态文件 404

**问题**: 前端页面可以访问，但静态资源 404

**解决方案**:

```bash
# 检查前端构建文件
ls -la /opt/video-system/frontend/dist

# 检查 Nginx root 配置
sudo nginx -t
sudo cat /etc/nginx/conf.d/video-system.conf | grep root

# 重新构建前端
cd /opt/video-system/frontend
npm run build
```

### 7. 性能优化

**数据库优化**:

```sql
-- 在 MySQL 中执行
SHOW VARIABLES LIKE 'max_connections';
SET GLOBAL max_connections = 200;

-- 检查慢查询
SHOW VARIABLES LIKE 'slow_query_log';
SET GLOBAL slow_query_log = 'ON';
```

**Nginx 优化**:

```nginx
# 在 /etc/nginx/nginx.conf 中添加
worker_processes auto;
worker_connections 1024;

# 启用 gzip 压缩
gzip on;
gzip_vary on;
gzip_min_length 1024;
gzip_types text/plain text/css application/json application/javascript text/xml application/xml;
```

---

## 备份和恢复

### 数据库备份

```bash
# 创建备份脚本
sudo vim /opt/scripts/backup-db.sh
```

```bash
#!/bin/bash
BACKUP_DIR="/opt/backups"
DATE=$(date +%Y%m%d_%H%M%S)
DB_NAME="videos"
DB_USER="videos"
DB_PASS="your_password"

mkdir -p $BACKUP_DIR
mysqldump -u $DB_USER -p$DB_PASS $DB_NAME > $BACKUP_DIR/videos_$DATE.sql

# 保留最近 7 天的备份
find $BACKUP_DIR -name "videos_*.sql" -mtime +7 -delete

echo "Backup completed: videos_$DATE.sql"
```

```bash
# 设置执行权限
chmod +x /opt/scripts/backup-db.sh

# 添加到 crontab（每天凌晨 2 点备份）
crontab -e
# 添加：0 2 * * * /opt/scripts/backup-db.sh
```

### 数据库恢复

```bash
mysql -u videos -p videos < /opt/backups/videos_20240101_020000.sql
```

### 文件备份

```bash
# 备份上传的文件
tar -czf /opt/backups/uploads_$(date +%Y%m%d).tar.gz /opt/video-system/backend/uploads

# 恢复
tar -xzf /opt/backups/uploads_20240101.tar.gz -C /
```

---

## 更新部署

### 更新后端

```bash
# 停止服务
sudo systemctl stop video-system

# 备份当前版本
cp -r /opt/video-system/backend /opt/video-system/backend.backup.$(date +%Y%m%d)

# 更新代码（如果使用 Git）
cd /opt/video-system/backend
git pull

# 或上传新文件

# 重新下载依赖（如果有新的依赖）
go mod download

# 重新静态编译
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o video-system main.go

# 设置执行权限
chmod +x video-system

# 启动服务
sudo systemctl start video-system

# 检查状态
sudo systemctl status video-system
```

### 更新前端

```bash
# 进入前端目录
cd /opt/video-system/frontend

# 更新代码
git pull  # 或上传新文件

# 安装依赖（如果有新依赖）
npm install

# 重新构建
npm run build

# 重启 Nginx（通常不需要，但建议）
sudo systemctl reload nginx
```

---

## 监控和日志

### 查看系统资源

```bash
# CPU 和内存使用
top
# 或
htop  # 需要安装: yum install htop

# 磁盘使用
df -h

# 网络连接
netstat -an | grep ESTABLISHED | wc -l
```

### 日志位置

- **后端日志**: `sudo journalctl -u video-system`
- **Nginx 访问日志**: `/var/log/nginx/video-system-access.log`
- **Nginx 错误日志**: `/var/log/nginx/video-system-error.log`
- **MySQL 日志**: `/var/log/mysqld.log`
- **系统日志**: `/var/log/messages`

---

## 安全建议

1. **修改默认密码**: 确保所有默认密码都已更改
2. **使用强 JWT Secret**: 使用随机生成的强密钥
3. **限制数据库访问**: 只允许 localhost 连接
4. **定期更新系统**: `yum update` 或 `dnf update`
5. **配置防火墙**: 只开放必要端口
6. **使用 HTTPS**: 配置 SSL 证书
7. **定期备份**: 设置自动备份任务
8. **监控日志**: 定期检查错误日志
9. **文件权限**: 确保敏感文件权限正确
10. **禁用不必要的服务**: 关闭不需要的系统服务

---

## 联系和支持

如果遇到问题，请检查：
1. 服务日志
2. 系统日志
3. 网络连接
4. 配置文件

---

**部署完成后，访问**: `http://your-server-ip` 或 `http://your-domain.com`

**默认管理员账号**: 首次运行会自动创建超级管理员，请查看后端日志获取初始密码。

---

*最后更新: 2024年*

