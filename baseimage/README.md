# ContainerSSH User Baseimage

OpenCUBE ContainerSSH base image. The image is based on OpenSUSE Leap 16.0.
This image contains an arm64-version of the ContainerSSH Agent.

On login, `kanidm-unixd` is automatically launched to fetch UID/GIDs from kanidm.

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


### kanidm-unixd Auto-Launch

Should you build your own baseimage, consider adding the `kanidm-unixd` autolaunch. Without this, you may see the message
`I have no name!` from processes like bash, which do not recognize your UID. 

Currently, ContainerSSH is instructed to launch the following command on container start:

```bash
/bin/bash -c 'if [ -f /usr/local/bin/start ]; then /usr/local/bin/start; else /bin/bash -li; fi'
```

If you want to add kanidm-unixd autolaunch, then copy over the `start` script in this repository at 
`baseimage/files/start` to `/usr/local/bin`.