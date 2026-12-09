ROOT := $(shell pwd)

VERSION=$(shell git describe --tags --long)
TARGET=$(ROOT)/build/cmmns
all:build

.PHONY:dep
dep:
	go mod tidy

.PHONY:build
build:dep
	mkdir -p $(ROOT)/build
	#cd internal/translation && gotext -srclang=en-US update -lang=en-US,zh-CN github.com/open-cmi/cmmns/main
	#cd main && CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_RTREE -DSQLITE_THREADSAFE=1" go build -ldflags "-X github.com/open-cmi/gobase/essential/cli.Version=${VERSION} -s -w" -o $(TARGET) main.go
	cd main && CGO_ENABLED=0 go build -ldflags "-X github.com/open-cmi/gobase/essential/cli.Version=${VERSION} -s -w" -o $(TARGET) main.go

BUILDDIR?=/usr/local
.PHONY:install
install:
	mkdir -p ${BUILDDIR}/bin
	cp -rfp ${TARGET} ${BUILDDIR}/bin/

.PHONY:clean
clean:
	rm -rf $(ROOT)/build/*
