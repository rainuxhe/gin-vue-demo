#!/bin/bash

export SERVER_PORT=8080
export SERVER_READ_TIMEOUT=30
export SERVER_WRITE_TIMEOUT=30
export DB_HOST=127.0.0.1
export DB_PORT=5432
export DB_USER=shortlink
export DB_PASSWORD=shortlink
export DB_NAME=shortlink
export DB_SSL_MODE=disable
export REDIS_ENABLED=false
export REDIS_HOST=redis
export REDIS_PORT=6379
export REDIS_DB=0
export LOG_LEVEL=info
export LOG_OUTPUT=console
export LOG_FILE_PATH=logs/app.log
export LOG_MAX_SIZE=100
export LOG_MAX_BACKUPS=3
export LOG_MAX_AGE=7
export JWT_SECRET=your-super-secret-key-change-in-production
export JWT_EXPIRE_TIME=6
export APP_DEFAULT_DOMAIN=localhost:8080

# 管理员用户配置
export ADMIN_USERNAME=admin
export ADMIN_PASSWORD=admin123
export ADMIN_NICKNAME="系统管理员"
export ADMIN_EMAIL=admin@example.com

binary_name="shortlink-backend"
script_dir=$(cd $(dirname $0) && pwd)

start() {
  if [ -f "$binary_name" ]; then
    echo "Starting $binary_name..."
  else
    echo "Building $binary_name..."
    go build -o $binary_name ./cmd/server
  fi
  nohup ${script_dir}/$binary_name -server > backend.log 2>&1 &
  # ./$binary_name --server
}

stop() {
  local pid=$(pgrep -f $binary_name)
  if [ -n "$pid" ]; then
    echo "Stopping $binary_name..."
    kill $pid
  else
    echo "No $binary_name process found."
  fi
}

restart() {
  stop
  start
}

status() {
  echo "Checking $binary_name status..."
  ps aux | grep $binary_name | grep -v grep
}

init-db() {
  if [ ! -f "$binary_name" ]; then
    echo "Building $binary_name..."
    go build -o $binary_name ./cmd/server
  fi
  ./$binary_name --init
}

build() {
  echo "Building $binary_name..."
  go build -o $binary_name ./cmd/server
}

main() {
  local option=$1
  case $option in
  start)
    start
    ;;
  stop)
    stop
    ;;
  restart)
    restart
    ;;
  status)
    status
    ;;
  init-db)
    init-db
    ;;
  build)
    build
    ;;
  *)
    echo "Usage:  {start|stop|restart|status|init-db|build}"
    exit 1
    ;;
  esac
}

main $@