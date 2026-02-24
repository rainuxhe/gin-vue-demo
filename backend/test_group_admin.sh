#!/bin/bash

echo "测试组管理员功能..."
echo "=================="

# 启动测试数据库
echo "1. 启动测试数据库..."
docker-compose -f docker-compose.test.yml up -d

# 等待数据库启动
sleep 5

# 运行测试
echo "2. 运行组管理员功能测试..."
go test ./internal/service -run TestGroupAdmin -v

# 清理
echo "3. 清理测试环境..."
docker-compose -f docker-compose.test.yml down

echo "测试完成!"