# Makefile — KinTrace 官方文档站本地预览/构建
HUGO ?= hugo
THEME_DIR ?= /tmp/oink
BIND ?= 127.0.0.1
PORT ?= 9320

.PHONY: dev serve build

# 离线开发：以本地 oink 主题目录替换 Hugo Module（无需访问 Go Proxy）
dev:
	GOWORK=off HUGO_MODULE_WORKSPACE=off HUGO_MODULE_REPLACEMENTS='github.com/pgsty/oink -> $(abspath $(THEME_DIR))' $(HUGO) server --renderToMemory --bind $(BIND) --port $(PORT) --baseURL http://$(BIND):$(PORT)/KinTrace/

# 在线开发：从 Go Proxy 拉取主题
serve:
	env -u HUGO_MODULE_REPLACEMENTS GOWORK=off HUGO_MODULE_WORKSPACE=off $(HUGO) server --bind $(BIND) --port $(PORT) --baseURL http://$(BIND):$(PORT)/KinTrace/

build:
	env -u HUGO_MODULE_REPLACEMENTS GOWORK=off HUGO_MODULE_WORKSPACE=off $(HUGO) --cleanDestinationDir --gc --minify --environment production --printPathWarnings
