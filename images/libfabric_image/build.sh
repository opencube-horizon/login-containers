#!/usr/bin/bash

NAME=containerssh-libfabric
TAG=0.1

buildah build \
       --layers --tls-verify=false \
        --registries-conf /etc/containers/registries.conf \
        --tag $NAME:$TAG \
        --compress \
        --format docker \
        --squash \
        .

podman image push \
  localhost/$NAME:$TAG \
  aam1.caps.cit.tum.de:5000/$NAME:$TAG \
  --tls-verify=false