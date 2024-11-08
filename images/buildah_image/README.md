# Custom Buildah Image

The Containerfile in this folder builds a custom buildah-enabled container image, compatible with ContainerSSH.
Compatibility is achieved by copying the pre-built ContainerSSH agent binary to the image.
In addition, the `containerssh` user (password: `containerssh`) is added, which as sudo permissions.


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

Upload the baseimage to your private repository using the name `containerssh-image-$USER` (or consult the authconfig configuration for the `baseimage_prefix`, if not set to `containerssh-image`).

## Accounts

- root
- build
- containerssh
    - is in group `sudo`
    - has password `containerssh`