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

## Container Images

Pushing a `v*` git tag (for example by publishing a release) builds `linux/amd64` and `linux/arm64` images and publishes
them to the GitHub Container Registry:

- `ghcr.io/opencube-horizon/login-containers/authconfig`, tagged with the git tag without the `v` prefix (`v1.2` becomes `1.2`)
- `ghcr.io/opencube-horizon/login-containers/containerssh`, tagged `<ContainerSSH version>-<repository release>` (`0.6.1-1.2`);
  a new suffix is a rebuild and may not contain functional changes

The `Makefile`s in `authconfig/` and `containerssh/` build the images locally, for the local platform only.

## Setup

Assumptions: 
- a running private container registry
- a running kanidm instance
- a running k8s instance
- a running CephFS cluster

First, create the following k8s namespace: 

```shell
kubectl create namespace containerssh-system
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

The files in `talos/` are Talos 1.15 machine-config documents for the **compute (worker) nodes only**.
Login containers never run on control-plane nodes (control-plane taint), so the control plane needs
nothing. Apply them as patches, not as extra documents: `usernamespaces-sysctl.yaml` then merges into
an existing `SysctlConfig`. A node's config may contain only one `SysctlConfig`, so appending a second
one fails validation with `duplicate document`. Either patch while rendering the worker config:

```bash
talosctl machineconfig patch worker.yaml -o worker.yaml \
  --patch @talos/usernamespaces-sysctl.yaml --patch @talos/opencube-seccomp.yaml
```

or patch running nodes (the change is lost if the node's config is later re-applied from a render without it):

```bash
talosctl -n $COMPUTE patch mc -p @talos/usernamespaces-sysctl.yaml -p @talos/opencube-seccomp.yaml
```

#### SecComp

Containers who wish to use perf cannot use the RuntimeDefault seccomp profile as it does not whitelist the `perf_event_open` syscall.
`talos/opencube-seccomp.yaml` is a `SeccompProfileConfig` document named `opencube.json`. Talos writes it to
`/var/lib/kubelet/seccomp/profiles/opencube.json`, so pods use it with `seccompProfile.type: Localhost` and
`localhostProfile: profiles/opencube.json` (as set by `authconfig`).

This profile implements the following profile:
https://github.com/moby/profiles/blob/main/seccomp/default.json 

For automatic addition of this profile to workloads that do not explicitly select the runtime default, run:
```bash
kubectl apply -f security/seccomp-mutation.yaml
```
This creates and binds a MutatingAdmissionPolicy, which adds the `seccompProfile` if it has not been set.

> **Note**: The OpenCUBE seccomp profile covers all syscalls that a container under the Baseline [Pod Security Standard](https://kubernetes.io/docs/concepts/security/pod-security-standards/) policy is allowed to use. The auto-injection logic is only valid for pods running in the `ns-{$USER,group-$GROUP}` namespaces. If, for some reason, you want such a namespace to be privileged, then pods can extend their capabilities beyond those allowed by the Baseline policy. If you run a _non-privileged_ container running in a _privileged_ namespace extending their capabilities beyond the Baseline policy, then the MutatingAdmissionPolicy will inject the OpenCUBE seccomp profile, which will then be _more restrictive_ than the RuntimeDefault. (Privileged containers ignore seccomp restrictions.)
> In such a niche case, make sure to set _both_ the non-Baseline capabilities _and_ the seccompProfile.type` to RuntimeDefault.

#### User Namespaces

Talos disables user namespaces by default (`user.max_user_namespaces: 0`). `talos/usernamespaces-sysctl.yaml`
sets it to `11255` on the compute nodes.

The Kubernetes `UserNamespacesSupport` feature gate is enabled by default in current Kubernetes
(checked with 1.38), so no feature-gate patch is needed. Do not set it in the
kubelet or API server config: in Talos 1.15 a `machine.kubelet` patch clashes with the `KubeletConfig`
document (`kubelet config is already set in v1alpha1 config`).

The use of user namespaces is optional. Apply the following .yaml file to make it mandatory:
```bash
kubectl apply -f security/userns-mutation.yaml
```
This creates and binds a MutatingAdmissionPolicy, which will automatically set the `hostUsers: false` setting, enabling user namespaces.

Next, apply:
```bash
kubectl apply -f security/userns-mutation.yaml
```
This creates and binds a ValidatingAdmissionPolicy, which makes sure that the `hostUsers: false` setting is set.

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