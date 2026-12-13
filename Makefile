ROOT := $(shell pwd)

include util.mk

TARGET=$(ROOT)/build/cmmns
all:build

.PHONY:dep
dep:
	go mod tidy

.PHONY:build
build:dep
	mkdir -p $(ROOT)/build
	CGO_ENABLED=1 go build $(BUILD_TAGS) -trimpath -ldflags "$(LDFLAGS) -s -w" -o $(TARGET) ./main
	# 如需纯go版sqlite3, 需要把cgo_sqlite3删掉,并关闭CGO_ENABLED

BUILDDIR?=/usr/local
.PHONY:install
install:
	mkdir -p ${BUILDDIR}/bin
	cp -rfp ${TARGET} ${BUILDDIR}/bin/

.PHONY:clean
clean:
	rm -rf $(ROOT)/build/*
