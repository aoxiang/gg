#!/bin/bash

# 视频管理系统快速部署脚本
# 适用于 CentOS 7/8/9
# 使用方法: sudo bash deploy.sh

set -e

echo "=========================================="
echo "视频管理系统 - CentOS 部署脚本"
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查是否为 root 用户
if [ "$EUID" -ne 0 ]; then 
    echo -e "${RED}请使用 root 用户运行此脚本${NC}"
    exit 1
fi

# 检测系统版本
if [ -f /etc/redhat-release ]; then
    OS_VERSION=$(cat /etc/redhat-release)
    echo -e "${GREEN}检测到系统: $OS_VERSION${NC}"
else
    echo -e "${RED}未检测到 CentOS 系统${NC}"
    exit 1
fi

# 检测包管理器
if command -v dnf &> /dev/null; then
    PKG_MANAGER="dnf"
    echo -e "${GREEN}使用 dnf 包管理器${NC}"
elif command -v yum &> /dev/null; then
    PKG_MANAGER="yum"
    echo -e "${GREEN}使用 yum 包管理器${NC}"
else
    echo -e "${RED}未找到包管理器${NC}"
    exit 1
fi

# 函数：安装 Go
install_go() {
    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}')
        echo -e "${GREEN}Go 已安装: $GO_VERSION${NC}"
        return
    fi
    
    echo -e "${YELLOW}正在安装 Go...${NC}"
    cd /tmp
    wget -q https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
    tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
    
    # 配置环境变量
    if ! grep -q "/usr/local/go/bin" /etc/profile; then
        echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
        echo 'export GOPATH=$HOME/go' >> /etc/profile
        echo 'export GOROOT=/usr/local/go' >> /etc/profile
    fi
    
    export PATH=$PATH:/usr/local/go/bin
    echo -e "${GREEN}Go 安装完成${NC}"
}

# 函数：安装 Node.js
install_nodejs() {
    if command -v node &> /dev/null; then
        NODE_VERSION=$(node --version)
        echo -e "${GREEN}Node.js 已安装: $NODE_VERSION${NC}"
        return
    fi
    
    echo -e "${YELLOW}正在安装 Node.js...${NC}"
    curl -fsSL https://rpm.nodesource.com/setup_18.x | bash -
    $PKG_MANAGER install -y nodejs
    echo -e "${GREEN}Node.js 安装完成${NC}"
}

# 函数：安装 MySQL
install_mysql() {
    if systemctl is-active --quiet mysqld; then
        echo -e "${GREEN}MySQL 已安装并运行${NC}"
        return
    fi
    
    echo -e "${YELLOW}正在安装 MySQL...${NC}"
    $PKG_MANAGER install -y mysql-server
    systemctl start mysqld
    systemctl enable mysqld
    
    # 获取临时密码
    TEMP_PASS=$(grep 'temporary password' /var/log/mysqld.log | awk '{print $NF}' | tail -1)
    if [ -n "$TEMP_PASS" ]; then
        echo -e "${YELLOW}MySQL 临时密码: $TEMP_PASS${NC}"
        echo -e "${YELLOW}请运行: mysql_secure_installation${NC}"
    fi
    
    echo -e "${GREEN}MySQL 安装完成${NC}"
}

# 函数：安装 Nginx
install_nginx() {
    if systemctl is-active --quiet nginx; then
        echo -e "${GREEN}Nginx 已安装并运行${NC}"
        return
    fi
    
    echo -e "${YELLOW}正在安装 Nginx...${NC}"
    if [ "$PKG_MANAGER" = "yum" ]; then
        $PKG_MANAGER install -y epel-release
    fi
    $PKG_MANAGER install -y nginx
    systemctl start nginx
    systemctl enable nginx
    echo -e "${GREEN}Nginx 安装完成${NC}"
}

# 主安装流程
echo -e "${YELLOW}开始安装依赖...${NC}"

# 更新系统
echo -e "${YELLOW}更新系统包...${NC}"
$PKG_MANAGER update -y

# 安装基础工具
echo -e "${YELLOW}安装基础工具...${NC}"
$PKG_MANAGER install -y wget curl git vim

# 安装各个组件
install_go
install_nodejs
install_mysql
install_nginx

# 配置防火墙
echo -e "${YELLOW}配置防火墙...${NC}"
if systemctl is-active --quiet firewalld; then
    firewall-cmd --permanent --add-service=http
    firewall-cmd --permanent --add-service=https
    firewall-cmd --reload
    echo -e "${GREEN}防火墙配置完成${NC}"
fi

echo ""
echo -e "${GREEN}=========================================="
echo -e "依赖安装完成！"
echo -e "==========================================${NC}"
echo ""
echo "下一步操作："
echo "1. 配置 MySQL 数据库（运行: mysql_secure_installation）"
echo "2. 创建数据库和用户（参考 DEPLOYMENT.md）"
echo "3. 上传项目文件到 /opt/video-system"
echo "4. 配置后端 .env 文件"
echo "5. 编译并启动后端服务"
echo "6. 构建前端并配置 Nginx"
echo ""
echo "详细步骤请参考: DEPLOYMENT.md"

