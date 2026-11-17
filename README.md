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
- a running CephFS cluster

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

### CephFS

CephFS is used for mounting a persisting home directory into each login container. This requires:

- a CephFS volume (not filesystem!)
- a CephFS subvolume
- set of specific capabilities: 

```
mgr "allow rw"
osd "allow rwx tag cephfs metadata=$FS_NAME, allow rw tag cephfs data=$FS_NAME"
mds "allow r fsname=$FS_NAME path=/volumes, allow rws fsname=$FS_NAME path=/volumes/$SUB_VOL"
mon "allow r fsname=$FS_NAME"
```

Modify the file `cephfs/helm-cephfs-config.yaml` to match your setup. In specific, adjust the `clusterID`s, the `monitors`, the `fsName` (which is the volume name / `$FS_NAME`), and the `subvolumeGroup` (which is `$SUB_VOL`). Also adjust the `{admin,user}{ID,Key}` to match the user used for the capabilities above. 

Apply the Helm chart via:

```bash 
kubectl create namespace ceph-csi-cephfs
helm repo add ceph-csi https://ceph.github.io/csi-charts
helm install \
  ceph-csi-cephfs \
  ceph-csi/ceph-csi-cephfs \
  --namespace ceph-csi-cephfs \
  -f helm-cephfs-config.yaml
```

> Note: It may happen that not all pods of this deployment will launch due to port collisions of the Prometheus Liveness endpoint. Editing the configuration with `kubectl -n ceph-csi-cephfs edit ...` is a reasonably quick way to resolve this.

### Talos

#### SecComp

Containers who wish to use perf cannot use the RuntimeDefault seccomp profile as it does not whitelist the `perf_event_open` syscall. Adjust the Talos machine config of your target worker nodes with the following command:

```bash
talosctl -n $NODEID patch mc -p talos/opencube-seccomp.yaml
```

This profile implements the following profile:
https://github.com/moby/profiles/blob/main/seccomp/default.json 

#### User Namespaces

The UserNamespaces support from Kubernetes needs some changes to the talos cluster.

Apply the following to the compute nodes:
```bash
talosctl -n $COMPUTE patch mc -p talos/usernamespaces-sysctl.yaml
talosctl -n $COMPUTE patch mc -p talos/usernamespaces-feature-gate-compute.yaml
```

This sets the sysctl `user.max_user_namespaces: "11255"` and enables the UserNamespacesSupport feature flag.

Apply the following to the control plane nodes:
```bash
talosctl -n $CONTROL patch mc -p talos/usernamespaces-feature-gate-control.yaml
```

This just sets the UserNamespacesSupport feature flag.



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

Each new user has a custom persistent volume claim, which holds their home directory. Adjust the template provided at `user-onboarding/home-pvc.yaml` by replacing the username. This PVC is configured to use CephFS.

> Note: Adapt the volumeMode and storage to your requirements.


## Base Image

Each user has a custom baseimage named `containerssh-image-$USER`. (Note: the prefix can be configured in the authconfig configuration.)
This baseimage must contain the ContainerSSH agent. Since only amd64 images are provided, you have to build it yourself if you use another architecture. The baseimage container file is available at [github.com/opencube-horizon/containers/containerssh/baseimage](https://github.com/opencube-horizon/containers/containerssh/baseimage).


## Debugging

Whenever an attempted SSH login into a login container fails, multiple components can be at fault. Unfortunately, user feedback regarding _which_ component has failed, is minimal.

### Faulting AuthConfig

Check that the AuthConfig service does not throw errors, for example because no connection to kanidm can be established:

```bash
kubectl -n containerssh-system logs <authconfig-podname>
```

### Faulting ContainerSSH Core

The ContainerSSH Core requests podw from the K8s cluster. This process can fail for a large number of reasons. Check whether this component fails:

```bash
kubectl -n containerssh-system logs <containerssh-podname>
```

### Faulting User Container

In some cases, log messages from the ContainerSSH core will be very limited. Check whether the cluster itself tells you more regarding _why_ a login container cannot be launched:

```bash
kubectl -n <user-ns> describe pod <user-pod>
kubectl -n <user-ns> logs <user-pod>
```

### Faulty CephFS

Check the CephFS CSI:

```bash
kubectl -n ceph-csi-cephfs get pods
kubectl -n ceph-csi-cephfs logs ceph-csi-cephfs-provisioner-...
kubectl -n ceph-csi-cephfs logs ceph-csi-cephfs-nodeplugin-...
```

Also verify whether CephFS itself is up and running!