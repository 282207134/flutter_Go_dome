#!/bin/bash

# Gin框架学习项目启动脚本

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  Gin框架学习项目${NC}"
    echo -e "${BLUE}================================${NC}"
}

# 检查Go是否安装
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go未安装，请先安装Go语言环境"
        exit 1
    fi
    
    GO_VERSION=$(go version)
    print_message "Go版本: $GO_VERSION"
}

# 安装依赖
install_deps() {
    print_message "正在安装项目依赖..."
    go mod tidy
    if [ $? -eq 0 ]; then
        print_message "依赖安装成功"
    else
        print_error "依赖安装失败"
        exit 1
    fi
}

# 构建项目
build_project() {
    print_message "正在构建项目..."
    mkdir -p build
    go build -o build/gin-study-project cmd/main.go
    if [ $? -eq 0 ]; then
        print_message "项目构建成功"
    else
        print_error "项目构建失败"
        exit 1
    fi
}

# 启动项目
start_project() {
    print_message "正在启动Gin学习项目..."
    print_message "服务将在 http://localhost:8080 启动"
    print_message "API文档: http://localhost:8080/swagger/index.html"
    print_message "按 Ctrl+C 停止服务"
    echo ""
    
    # 启动服务
    ./build/gin-study-project
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  start     启动项目 (默认)"
    echo "  build     仅构建项目"
    echo "  deps      仅安装依赖"
    echo "  clean     清理构建文件"
    echo "  help      显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 start   # 启动项目"
    echo "  $0 build   # 构建项目"
    echo "  $0 clean   # 清理文件"
}

# 清理构建文件
clean_build() {
    print_message "正在清理构建文件..."
    rm -rf build/
    print_message "清理完成"
}

# 主函数
main() {
    print_header
    
    # 检查参数
    case "${1:-start}" in
        "start")
            check_go
            install_deps
            build_project
            start_project
            ;;
        "build")
            check_go
            build_project
            ;;
        "deps")
            check_go
            install_deps
            ;;
        "clean")
            clean_build
            ;;
        "help"|"-h"|"--help")
            show_help
            ;;
        *)
            print_error "未知选项: $1"
            show_help
            exit 1
            ;;
    esac
}

# 信号处理
trap 'print_message "正在停止服务..."; exit 0' INT TERM

# 运行主函数
main "$@"