# Login-Containers via ContainerSSH

This repository contains configuration and containerfile definitions for a login-container programming environment on 
the basis of ContainerSSH.

The setup uses ContainerSSH to accept SSH requests, which are authenticated either via password+TOTP or a public key
using a bridging-backend between ContainerSSH and kanidm. Both the main ContainerSSH system and the authentication 
bridge is deployed in a Kubernetes environment. The actual login containers are also run in Kubernetes, but in a separate namespace.
The base login image supports nested container building using buildah and FUSE. A private registry is used to host
the per-user login images.

Users maintain a shared state across container instances using per-user persistent volumes, which are mounted to 
`/home/$USER`.

## Setup

Assumptions: 
- a running private container registry
- a running kanidm instance
- a running k8s instance

First, create the two k8s namespaces: 

```shell
kubectl create namespace containerssh-system
kubectl create namespace containerssh-guests
```

### ContainerSSH Authconfig
This deployment is responsible for serving authentication and configuration requests made by the ContainerSSH system.
Authentication is forwarded to kanidm. Configuration requests allow for per-user configurations, such as custom 
persistent volume claims or per-user container images.

Build the ContainerSSH AuthConfig image by following the README in folder `authconfig/`.

### ContainerSSH Core

The ContainerSSH Core is responsible for handling the incoming SSH connection requests and handing them a login into a spawned container. Follow the README in the `containerssh` folder for build and deployment instructions.

## User Onboarding

In order to onboard users to use the login container system, two fundamental steps are necessary.

### Kanidm onboarding
Follow the most-recent kanidm documentation to onboard users.

At the time of writing, a new user can be added as follows:

```shell
kandim person create $USERNAME "$USERNAME_DESCRIPTION"
kanidm person credential create-reset-token $USERNAME
```
Send the reset link to the user.

To add an SSH public key:

```shell
kanidm person ssh add-publickey $USERNAME "$KEYNAME" $KEY
```

### Persistent Volume Claim

Each new user has a custom persistent volume claim, which holds their home directory. Create one as follows 
(replacing `$USER` with the respective username):

```shell
kubectl apply -f - <<EOF
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: containerssh-volume-claim-$USER
  namespace: containerssh-guests
spec:
  accessModes:
    - ReadWriteOnce
  volumeMode: Filesystem
  resources:
    requests:
      storage: 10Gi
EOF
```

> Note: Adapt the volumeMode and storage to your requirements.


## Base Image

Each user has a custom baseimage named `containerssh-image-$USER`. (Note: the prefix can be configured in the authconfig configuration.)
This baseimage must contain the ContainerSSH agent. Since only amd64 images are provided, you have to build it yourself if you use another architecture. 
Follow the README in the folder `baseimage`.

### Buildah image

If you want to have a login container capable of building images (inside a container), then build the image in `images/buildah_image`.
Push it to the registry of your choice, again naming it `containerssh-image-$USER`. During next logon, you should be able to run `buildah`.
Follow the README in the folder `images/buildah_image`.