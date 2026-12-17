#!/bin/bash
# Wielbicycle Storefront - 快速服务器部署脚本
# 使用方法：bash quick-deploy.sh

# ============ 配置区域 ============
# 修改以下变量为你的服务器信息
SERVER_USER="your_username"           # SSH 用户名
SERVER_HOST="your_server_ip"          # 服务器 IP 或域名
SERVER_PATH="/public_html/wielbicycle-storefront"     # 服务器上的目标路径
SSH_PORT="22"                         # SSH 端口，默认 22

# ============ 部署流程 ============

echo "=========================================="
echo "  Wielbicycle Storefront 服务器部署工具"
echo "=========================================="
echo ""

# 检查构建产物
if [ ! -d ".output/public" ]; then
    echo "❌ 错误：找不到构建产物"
    echo "   请先运行：npm run generate"
    exit 1
fi

echo "✓ 找到构建产物"
echo ""

# 打包文件
echo "📦 正在打包文件..."
tar -czf wielbicycle-storefront-static-site-deployment.tar.gz -C .output/public .

if [ $? -eq 0 ]; then
    echo "✓ 打包完成：wielbicycle-storefront-static-site-deployment.tar.gz"
else
    echo "❌ 打包失败"
    exit 1
fi
echo ""

# 上传到服务器
echo "📤 正在上传到服务器..."
echo "   服务器：$SERVER_HOST"
echo "   路径：$SERVER_PATH"
echo ""

scp -P "$SSH_PORT" wielbicycle-storefront-static-site-deployment.tar.gz "$SERVER_USER@$SERVER_HOST:/tmp/"

if [ $? -ne 0 ]; then
    echo "❌ 上传失败，请检查服务器连接信息"
    exit 1
fi

echo "✓ 上传完成"
echo ""

# SSH 执行部署命令
echo "🚀 正在服务器上部署..."
printf -v quoted_server_path '%q' "$SERVER_PATH"
ssh -p "$SSH_PORT" "$SERVER_USER@$SERVER_HOST" "bash -s -- ${quoted_server_path}" << 'ENDSSH'
    set -euo pipefail
    project_directory="$1"
    if [[ "$project_directory" != /*/wielbicycle-storefront ]]; then
        echo "Wielbicycle storefront target must be an absolute path ending in /wielbicycle-storefront" >&2
        exit 1
    fi
    mkdir -p -- "$project_directory"
    cd -- "$project_directory"

    if [ -d "_nuxt" ]; then
        tar -czf "../wielbicycle-storefront-backup-$(date +%Y%m%d-%H%M%S).tar.gz" .
    fi

    rm -rf -- "${project_directory:?}/"*
    tar -xzf /tmp/wielbicycle-storefront-static-site-deployment.tar.gz -C "$project_directory"
    chmod -R 755 -- "$project_directory"
    find "$project_directory" -type f -exec chmod 644 {} \;
    rm -- /tmp/wielbicycle-storefront-static-site-deployment.tar.gz
    echo "   Wielbicycle storefront deployment complete"
ENDSSH

if [ $? -eq 0 ]; then
    echo ""
    echo "=========================================="
    echo "  ✅ 部署成功！"
    echo "=========================================="
    echo ""
    echo "访问以下 URL 测试："
    echo "  https://你的域名.com/wielbicycle-storefront/fr/"
    echo "  https://你的域名.com/wielbicycle-storefront/de/"
    echo "  https://你的域名.com/wielbicycle-storefront/es/"
    echo ""
else
    echo ""
    echo "❌ 部署失败"
    exit 1
fi

# 清理本地临时文件
rm wielbicycle-storefront-static-site-deployment.tar.gz
