#!/usr/bin/bash

go mod tidy
go build \
  -ldflags '-linkmode external -s -w -extldflags "--static"' \
  -tags 'osusergo,netgo,static_build'