# 数据库监控工具 Makefile

# 变量定义
BINARY_NAME=db_monitor
INSTALL_DIR=/etc/zabbix/monitor_scripts
ZABBIX_USER=zabbix

# 默认目标
.PHONY: all
all: build install

# 构建目标
.PHONY: build
build:
	@echo "正在构建 $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) .

# 安装目标
.PHONY: install
install: build
	@echo "正在安装到 $(INSTALL_DIR)..."
	@sudo mkdir -p $(INSTALL_DIR)
	@sudo cp $(BINARY_NAME) $(INSTALL_DIR)/
	@sudo chown $(ZABBIX_USER):$(ZABBIX_USER) $(INSTALL_DIR)/$(BINARY_NAME)
	@sudo chmod 755 $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "安装完成！二进制文件位于: $(INSTALL_DIR)/$(BINARY_NAME)"

# 清理目标
.PHONY: clean
clean:
	@echo "正在清理..."
	@rm -f $(BINARY_NAME)
	@echo "清理完成"

# 卸载目标
.PHONY: uninstall
uninstall:
	@echo "正在卸载..."
	@sudo rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "卸载完成"

# 测试目标
.PHONY: test
test:
	@echo "正在运行测试..."
	go test ./...

# 格式化代码
.PHONY: fmt
fmt:
	@echo "正在格式化代码..."
	go fmt ./...

# 检查代码
.PHONY: vet
vet:
	@echo "正在检查代码..."
	go vet ./...

# 帮助信息
.PHONY: help
help:
	@echo "可用的目标:"
	@echo "  all       - 构建并安装项目（默认）"
	@echo "  build     - 构建项目"
	@echo "  install   - 构建并安装到 $(INSTALL_DIR)"
	@echo "  clean     - 清理构建文件"
	@echo "  uninstall - 卸载程序"
	@echo "  test      - 运行测试"
	@echo "  fmt       - 格式化代码"
	@echo "  vet       - 检查代码"
	@echo "  help      - 显示此帮助信息"
