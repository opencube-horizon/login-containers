.PHONY: main.go

TAG ?= 0.4

all: main

main: src/main.go
	buildah build \
		--layers \
		--tag containerssh-authconfig:$(TAG) \
		--compress \
		--squash \
		.