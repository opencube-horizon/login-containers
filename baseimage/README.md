# ContainerSSH User Baseimage

OpenCUBE ContainerSSH base image. The image is based on OpenSUSE Leap 16.0.
This image contains an arm64-version of the ContainerSSH Agent.

## Build

Run `make` to build.

Upload the created baseimage to harbor with name `containerssh-image-$USER`.

> The name format is: `<baseimage_prefix>-$USER`, where `<baseimage_prefix>` is defined in the configuration for the `authconfig` pod.

## Accounts

- root
- containerssh
  - is in group `sudo`
  - has password `containerssh`


## Custom Baseimage

You can easily build your own baseimage using whatever distribution you require. Some constraints are present, though:

1. Retain the ContainerSSH Agent binary. Check the existing baseimage Containerfile for instructions. Use for example a golang-builder image for building the agent.
2. Create a local, non-root user with UID 1001. This is necessary due to Talos Pod Security Admission (PSA) restrictions.