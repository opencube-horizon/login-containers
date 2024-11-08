#!/usr/bin/bash

NAME=containerssh-baseimage
TAG=0.3

buildah build \
       --layers --tls-verify=false \
        --registries-conf /etc/containers/registries.conf \
        --tag $NAME:$TAG \
        --compress \
        --format docker \
        --squash \
        --file Dockerfile

podman image push \
  localhost/$NAME:$TAG \
  aam1.caps.cit.tum.de:5001/$NAME:$TAG \
  --tls-verify=False