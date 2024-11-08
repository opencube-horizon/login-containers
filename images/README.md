# Login Container Images

This directory contains containerfiles for all relevant OpenCUBE login container images.

- `agent` is a submodule clone of the ContainerSSH agent image, which needs to be manually built for non-x86_64 platforms
- `baseimage` is the login container baseimage
- `buildah_image` contains a buildah-enabled container image
- `libfabric_image` contains a CXI-enabled libfabric image
- `osu_image` contains an image with the OSU Microbenchmark Suite

Consult the READMEs of each directory for further instructions.

## Build the ContainerSSH agent image

Run the following command to build the ContainerSSH agent image:

```shell
#!/usr/bin/bash

NAME=containerssh-agent
TAG=0.1

go generate
go build

buildah build \
       --layers --tls-verify=false \
        --registries-conf /etc/containers/registries.conf \
        --tag $NAME:$TAG \
        --compress \
        --squash \
        .

podman image push \
  localhost/$NAME:$TAG \
  harbor.pt.horizon-opencube.eu/containerssh-system/$NAME:$TAG
```