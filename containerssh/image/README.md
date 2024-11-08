# ContainerSSH Container Image

Since the official ContainerSSH images do not contain arm64 builds, build the image yourself.

1. Download the most-recent ContainerSSH binary at https://github.com/ContainerSSH/ContainerSSH/releases
2. Rename the binary to `containerssh` and put it this (`cohntainerssh/image`) folder
3. Build the container, e.g. using buildah: 

```shell
buildah build \
        --layers \
        --tag containerssh:$TAG \
        --compress \
        --squash \
        .
```

4. Upload the custom image to the deployed private registry
   - also upload it with the `:latest` tag!
