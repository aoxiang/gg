# Nginx 配置指南

本文档详细说明如何配置 Nginx 来部署视频管理系统。

## 目录

- [快速开始](#快速开始)
- [配置文件说明](#配置文件说明)
- [部署步骤](#部署步骤)
- [HTTPS 配置](#https-配置)
- [性能优化](#性能优化)
- [常见问题](#常见问题)

---

## 快速开始

### 1. 安装 Nginx

```bash
# CentOS 7
sudo yum install -y epel-release
sudo yum install -y nginx

# CentOS 8/9
sudo dnf install -y nginx

# 启动并设置开机自启
sudo systemctl start nginx
sudo systemctl enable nginx
```

### 2. 复制配置文件

```bash
# 将项目中的 nginx.conf 复制到 Nginx 配置目录
sudo cp nginx.conf /etc/nginx/conf.d/video-system.conf
```

### 3. 修改配置

编辑配置文件，修改以下关键参数：

```bash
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

### 4. 测试并重启

```bash
# 测试配置文件语法
sudo nginx -t

# 如果测试通过，重启 Nginx
sudo systemctl restart nginx

# 查看状态
sudo systemctl status nginx
```

---

## 配置文件说明

### 主要配置项

#### 1. 前端静态文件服务

```nginx
location / {
    try_files $uri $uri/ /index.html;
}
```

- **作用**: 处理 Vue Router 的 history 模式路由
- **原理**: 如果请求的文件不存在，返回 `index.html`，由前端路由处理

#### 2. API 反向代理

```nginx
location /api {
    proxy_pass http://127.0.0.1:8080;
    # ... 其他配置
}
```

- **作用**: 将所有 `/api` 开头的请求转发到后端 Gin 服务（端口 8080）
- **原理**: Nginx 作为反向代理，前端通过 `/api` 访问后端，实际请求被转发到 `localhost:8080`

#### 3. 上传文件访问

```nginx
location /uploads {
    alias /opt/video-system/backend/uploads;
}
```

- **作用**: 提供上传文件的静态访问
- **原理**: 直接通过 Nginx 提供文件服务，无需经过后端

### 路径映射关系

| 前端请求路径 | Nginx 处理 | 实际目标 |
|------------|-----------|---------|
| `/` | 返回 `index.html` | 前端路由 |
| `/api/*` | 反向代理 | `http://127.0.0.1:8080/api/*` |
| `/uploads/*` | 静态文件服务 | `/opt/video-system/backend/uploads/*` |

---

## 部署步骤

### 完整部署流程

#### 1. 确认项目路径

```bash
# 假设项目部署在以下路径
/opt/video-system/
├── backend/
│   ├── video-system      # 编译后的可执行文件
│   ├── uploads/          # 上传文件目录
│   └── .env              # 配置文件
└── frontend/
    └── dist/             # 前端构建后的文件
```

#### 2. 设置文件权限

```bash
# 设置前端文件权限
sudo chown -R nginx:nginx /opt/video-system/frontend/dist
sudo chmod -R 755 /opt/video-system/frontend/dist

# 设置上传目录权限（确保后端可以写入）
sudo chown -R root:root /opt/video-system/backend/uploads
sudo chmod -R 755 /opt/video-system/backend/uploads
```

#### 3. 配置 Nginx

```bash
# 编辑配置文件
sudo vim /etc/nginx/conf.d/video-system.conf

# 修改以下内容：
# - server_name: 您的域名或 IP
# - root: 前端 dist 目录路径
# - alias: 后端 uploads 目录路径
```

#### 4. 测试配置

```bash
# 测试配置文件语法
sudo nginx -t

# 输出示例：
# nginx: the configuration file /etc/nginx/nginx.conf syntax is ok
# nginx: configuration file /etc/nginx/nginx.conf test is successful
```

#### 5. 重启服务

```bash
# 重启 Nginx
sudo systemctl restart nginx

# 查看状态
sudo systemctl status nginx

# 查看日志（如果有问题）
sudo tail -f /var/log/nginx/video-system-error.log
```

#### 6. 验证部署

```bash
# 访问前端页面
curl http://your-domain.com

# 测试 API（应该返回 JSON）
curl http://your-domain.com/api/health

# 检查上传文件访问
curl -I http://your-domain.com/uploads/test.jpg
```

---

## HTTPS 配置

### 使用 Let's Encrypt 免费证书

#### 1. 安装 Certbot

```bash
# CentOS 7
sudo yum install -y certbot python3-certbot-nginx

# CentOS 8/9
sudo dnf install -y certbot python3-certbot-nginx
```

#### 2. 获取证书

```bash
# 替换为您的域名
sudo certbot --nginx -d your-domain.com

# 如果有多个域名
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
```

Certbot 会自动：
- 获取 SSL 证书
- 配置 Nginx
- 设置自动续期

#### 3. 手动配置 HTTPS（可选）

如果不想使用 Certbot，可以手动配置：

1. 取消注释 `nginx.conf` 中的 HTTPS 配置部分
2. 修改 SSL 证书路径
3. 重启 Nginx

```bash
sudo vim /etc/nginx/conf.d/video-system.conf
# 取消注释 HTTPS server 块
sudo systemctl restart nginx
```

#### 4. 测试自动续期

```bash
# 测试续期（不会真正续期）
sudo certbot renew --dry-run

# 查看续期状态
sudo certbot certificates
```

---

## 性能优化

### 1. 启用 Gzip 压缩

编辑 `/etc/nginx/nginx.conf`，在 `http` 块中添加：

```nginx
http {
    # ... 其他配置
    
    # Gzip 压缩
    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_proxied any;
    gzip_comp_level 6;
    gzip_types
        text/plain
        text/css
        text/xml
        text/javascript
        application/json
        application/javascript
        application/xml+rss
        application/atom+xml
        image/svg+xml;
}
```

### 2. 静态资源缓存

已在配置文件中设置：

```nginx
location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
    expires 30d;
    add_header Cache-Control "public, immutable";
    access_log off;
}
```

### 3. 连接数优化

编辑 `/etc/nginx/nginx.conf`：

```nginx
events {
    worker_connections 1024;
    use epoll;
}

http {
    worker_processes auto;
    # ... 其他配置
}
```

### 4. 日志优化

如果访问量很大，可以关闭静态资源的访问日志：

```nginx
location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
    access_log off;  # 已在配置中设置
}
```

---

## 常见问题

### 1. 502 Bad Gateway

**原因**: 后端服务未启动或端口不正确

**排查**:

```bash
# 检查后端服务是否运行
sudo systemctl status video-system

# 检查端口是否监听
sudo netstat -tlnp | grep 8080
# 或
sudo ss -tlnp | grep 8080

# 检查后端日志
sudo journalctl -u video-system -n 50
```

**解决**: 启动后端服务

```bash
sudo systemctl start video-system
```

### 2. 404 Not Found（前端页面）

**原因**: 前端文件路径不正确或文件不存在

**排查**:

```bash
# 检查前端文件是否存在
ls -la /opt/video-system/frontend/dist

# 检查 Nginx root 配置
sudo grep -r "root" /etc/nginx/conf.d/video-system.conf

# 检查文件权限
ls -la /opt/video-system/frontend/dist/index.html
```

**解决**: 

```bash
# 重新构建前端
cd /opt/video-system/frontend
npm run build

# 检查文件权限
sudo chown -R nginx:nginx /opt/video-system/frontend/dist
```

### 3. API 请求失败（CORS 错误）

**原因**: CORS 配置问题

**排查**: 检查浏览器控制台错误信息

**解决**: 确保后端 CORS 配置正确，允许 Nginx 域名访问

### 4. 上传文件大小限制

**原因**: Nginx 或后端限制了文件大小

**解决**:

```nginx
# Nginx 配置（已在配置文件中设置）
client_max_body_size 500M;
```

后端 Gin 配置（已在代码中设置）：
```go
r.MaxMultipartMemory = 500 << 20 // 500MB
```

### 5. 静态资源加载慢

**解决**: 

1. 启用 Gzip 压缩（见性能优化部分）
2. 使用 CDN（可选）
3. 检查服务器带宽和网络

### 6. 日志文件过大

**解决**: 配置日志轮转

创建 `/etc/logrotate.d/nginx-video-system`:

```
/var/log/nginx/video-system-*.log {
    daily
    missingok
    rotate 14
    compress
    delaycompress
    notifempty
    create 0640 nginx adm
    sharedscripts
    postrotate
        [ -f /var/run/nginx.pid ] && kill -USR1 `cat /var/run/nginx.pid`
    endscript
}
```

---

## 安全建议

1. **使用 HTTPS**: 生产环境必须使用 HTTPS
2. **限制访问**: 使用防火墙限制不必要的端口访问
3. **定期更新**: 保持 Nginx 和系统更新
4. **日志监控**: 定期检查错误日志，发现异常访问
5. **文件权限**: 确保文件权限设置正确，避免敏感文件泄露

---

## 相关命令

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

# 开机自启
sudo systemctl enable nginx
```

### 日志查看

```bash
# 访问日志
sudo tail -f /var/log/nginx/video-system-access.log

# 错误日志
sudo tail -f /var/log/nginx/video-system-error.log

# 实时查看所有日志
sudo tail -f /var/log/nginx/*.log
```

### 配置测试

```bash
# 测试配置文件语法
sudo nginx -t

# 查看配置文件路径
sudo nginx -T | grep "configuration file"

# 查看已加载的配置
sudo nginx -T
```

---

## 参考资源

- [Nginx 官方文档](https://nginx.org/en/docs/)
- [Let's Encrypt 文档](https://letsencrypt.org/docs/)
- [Vue Router History 模式](https://router.vuejs.org/guide/essentials/history-mode.html)

