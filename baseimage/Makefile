.PHONY: main.go

TAG ?= 0.4

all: main

main: 
	buildah build \
    	--layers \
        --tag containerssh-baseimage:$(TAG) \
        --compress \
        --squash \
        --file Containerfile