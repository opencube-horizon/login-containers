.PHONY: main.go

TAG ?= 0.6

all: main

main: 
	buildah build \
		--layers \
		--tag containerssh:$(TAG) \
		--compress \
		--squash \
		--file Containerfile