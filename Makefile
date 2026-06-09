VERSION := $(shell cat VERSION)
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -X 'file-monitor/server.Version=$(VERSION)' -X 'file-monitor/server.BuildTime=$(BUILD_TIME)'

.PHONY: all build frontend clean run dev package

all: frontend build

frontend:
	cd frontend && npm install && npm run build

build:
	go build -ldflags="$(LDFLAGS)" -o file-monitor .

clean:
	rm -f file-monitor
	rm -rf dist
	rm -rf build/FileMonitor.app
	rm -f build/文件监控工具-*.dmg

run: build
	./file-monitor

dev:
	cd frontend && npm run dev

# --- 打包 ---

package: frontend build
	bash build/package.sh $(VERSION)

# dmg 打包（需要 create-dmg: brew install create-dmg）
dmg: package
	rm -f "build/文件监控工具-$(VERSION).dmg"
	create-dmg \
		--volname "文件监控工具" \
		--volicon "build/FileMonitor.app/Contents/Resources/icon.icns" \
		--window-pos 200 120 \
		--window-size 480 320 \
		--icon-size 80 \
		--icon "FileMonitor.app" 150 160 \
		--app-drop-link 330 160 \
		"build/文件监控工具-$(VERSION).dmg" \
		build/FileMonitor.app/
