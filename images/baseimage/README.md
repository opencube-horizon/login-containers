# ContainerSSH User Baseimage
OpenCUBE ContainerSSH base image.


## Build

```shell
buildah build \
        --layers \
        --tag containerssh-baseimage:$TAG \
        --compress \
        --squash \
        .
```
Note: You will need the `localhost/containerssh-agent:0.1` image present in your image store. Follow the README in `images/agent` to build the binary.
Run `buildah build --tag containerssh-agent:0.1 --compress --squash .` to build the container image.

Upload the baseimage to your private repository using the name `containerssh-image-$USER`.
(More specifically, you need to name it `<baseimage_prefix>-$USER`, where `<baseimage_prefix>` is defined in the configuration for the `authconfig` pod.)

## Accounts

- root
- containerssh
  - is in group `sudo`
  - has password `containerssh`
