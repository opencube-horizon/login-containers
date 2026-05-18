# ContainerSSH

This folder contains the image and k8s configs for the ContainerSSH Core service. It is responsible for accepting SSH connections, requesting a Kubernetes pod and forwarding the SSH connection into a PTY in the spawned pod.

## Build the ContainerSSH image

Currently there is no arm64 image of ContainerSSH. Run `make` to build one and push it to harbor.
 
Next, create a host-key using:

```bash
openssl genrsa | \
kubectl -n containerssh-system \
	create secret generic containerssh-hostkey \
	--from-file=host.key=/dev/stdin
```

The host RSA key is used to encrypt traffic between the AuthConfig and the ContainerSSH Core services.

## Create k8s service account

A K8s service account is needed to grant ContainerSSH enough permissions to launch pods in the `containerssh-guests` namespace.

Run the `service-account.yaml` file in the `containerssh/configs` folder to create one.

## Deploy
Run the `configmap.yaml`, `deployment.yaml`, and `service.yaml` files.

The last step will launch the `containerssh`. It currently exposes port 32222 per node using a NodePort service. 