ROOT := $(shell pwd)

include version.mk

TAG_LIST :=
ifeq ($(DEV),1)
    TAG_LIST += dev
endif
TAG_LIST += $(EXTRA_TAGS)

FINAL_TAGS := $(strip $(TAG_LIST))
BUILD_TAGS := $(if $(FINAL_TAGS),-tags="$(FINAL_TAGS)")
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
	CGO_ENABLED=0 go build $(BUILD_TAGS) -ldflags "$(LDFLAGS) -s -w" -o $(TARGET) ./main

BUILDDIR?=/usr/local
.PHONY:install
install:
	mkdir -p ${BUILDDIR}/bin
	cp -rfp ${TARGET} ${BUILDDIR}/bin/

.PHONY:clean
clean:
	rm -rf $(ROOT)/build/*
