# 快速开始指南

本文档提供最快速的部署步骤，适合有经验的用户。详细文档请参考 [DEPLOYMENT.md](./DEPLOYMENT.md)。

## 一键安装依赖（可选）

```bash
# 下载并运行自动安装脚本
sudo bash deploy.sh
```

## 手动部署步骤

### 1. 安装依赖（5分钟）

```bash
# 更新系统
sudo yum update -y  # CentOS 7
# 或
sudo dnf update -y  # CentOS 8/9

# 安装 Go 1.21+
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 安装 Node.js 18+
curl -fsSL https://rpm.nodesource.com/setup_18.x | sudo bash -
sudo yum install -y nodejs  # 或 sudo dnf install -y nodejs

# 安装 MySQL 8.0
sudo yum install -y mysql-server
sudo systemctl start mysqld
sudo systemctl enable mysqld

# 安装 Nginx
sudo yum install -y epel-release nginx  # CentOS 7
# 或
sudo dnf install -y nginx  # CentOS 8/9
sudo systemctl start nginx
sudo systemctl enable nginx
```

### 2. 配置数据库（2分钟）

```bash
# 登录 MySQL（使用临时密码）
sudo grep 'temporary password' /var/log/mysqld.log
mysql -u root -p

# 在 MySQL 中执行
CREATE DATABASE videos CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'videos'@'localhost' IDENTIFIED BY 'YourSecurePassword123!';
GRANT ALL PRIVILEGES ON videos.* TO 'videos'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 3. 部署后端（3分钟）

```bash
# 创建目录
sudo mkdir -p /opt/video-system
sudo chown $USER:$USER /opt/video-system

# 上传项目文件到 /opt/video-system
# （使用 Git、SCP 或 FTP）

# 配置环境变量
cd /opt/video-system/backend
cp .env.example .env
vim .env  # 编辑数据库密码等配置

# 创建上传目录
mkdir -p uploads/qr-codes

# 下载依赖
go mod download

# 静态编译（在 CentOS 服务器上执行）
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o video-system main.go

# 设置执行权限
chmod +x video-system

# 创建服务
sudo vim /etc/systemd/system/video-system.service
# 复制 DEPLOYMENT.md 中的服务配置

# 启动服务
sudo systemctl daemon-reload
sudo systemctl start video-system
sudo systemctl enable video-system
sudo systemctl status video-system
```

### 4. 部署前端（2分钟）

```bash
cd /opt/video-system/frontend

# 安装依赖
npm install

# 构建
npm run build

# 配置 Nginx
sudo vim /etc/nginx/conf.d/video-system.conf
# 复制 DEPLOYMENT.md 中的 Nginx 配置

# 重启 Nginx
sudo nginx -t
sudo systemctl restart nginx
```

### 5. 配置防火墙（1分钟）

```bash
sudo firewall-cmd --permanent --add-service=http
sudo firewall-cmd --permanent --add-service=https
sudo firewall-cmd --reload
```

## 验证部署

1. 访问 `http://your-server-ip`
2. 查看后端日志：`sudo journalctl -u video-system -f`
3. 查看 Nginx 日志：`sudo tail -f /var/log/nginx/video-system-error.log`

## 常见问题

- **后端无法启动**: 检查 `.env` 配置和数据库连接
- **前端 404**: 检查 Nginx 配置和 `dist` 目录
- **数据库连接失败**: 检查 MySQL 用户权限和密码

详细故障排查请参考 [DEPLOYMENT.md](./DEPLOYMENT.md)。

