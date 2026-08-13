.PHONY: main.go

TAG ?= 0.7

all: main

main: src/main.go
	buildah build \
		--layers \
		--tag containerssh-authconfig:$(TAG) \
		--env VERSION="$(TAG)" \
		--env TIMESTAMP="$$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		--compress \
		--squash \
		.