#!/usr/bin/bash

NAME=containerssh-osu
TAG=0.4
cp -R ~/build/libfabric_monitor_build .

buildah build \
       --layers --tls-verify=false \
        --registries-conf /etc/containers/registries.conf \
        --tag $NAME:$TAG \
        --compress \
        --format docker \
        --squash \
        . \
&& \
podman image push \
  localhost/$NAME:$TAG \
  aam1.caps.cit.tum.de:5000/$NAME:$TAG \
  --tls-verify=false \
&& \
podman image push \
  localhost/$NAME:$TAG \
  aam1.caps.cit.tum.de:5000/$NAME:latest \
  --tls-verify=false