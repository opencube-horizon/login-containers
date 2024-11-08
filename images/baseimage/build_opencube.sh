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
        --file Dockerfile_Opencube

podman image push \
  localhost/$NAME:$TAG \
  harbor.pt.horizon-opencube.eu/containerssh-system/$NAME:$TAG