# ContainerSSH AuthConfig

This folder contains the source code, k8s configuration, and container image for the custom ContainerSSH Authentication 
& Configuration bridge.

Authentication requests are handled by an external kanidm service. Configuration requests handle per-user settings such 
as persistent volumes or per-user container images.

## Build the Container Image

1. Build the container using `make`
2. Upload the container image to harbor:

```bash
TAG=...
podman image push localhost/containerssh-authconfig:$TAG harbor.pt.horizon-opencube.eu/containerssh-system/authconfig:$TAG
podman image push localhost/containerssh-authconfig:$TAG harbor.pt.horizon-opencube.eu/containerssh-system/authconfig:latest
```


## Generate TLS Keys
The connection between ContainerSSH and the ContainerSSH AuthConfig bridge is secured via TLS to avoid sending
passwords via plaintext. For this, run the `generate_keys.sh` script, which will generate both a CA key & certificate
(which requires a passphrase!) and a client key & certificate in the folder `./keys`. Prior to running the script,
adjust it to your liking (especially with respect to the `-subj`). Do note however that the `DNS.[1-3]` fields are 
coordinated with the service names, as defined in the K8s Service. Changing these fields implies changing the DNS entry
at which the service is reachable from within the cluster.

Once you created the keys, make them available within Kubernetes: 

```shell
kubectl -n containerssh-system create secret tls containerssh-authconfig-cert --cert=cert.crt --key=cert.key
kubectl -n containerssh-system create secret generic containerssh-authconfig-ca --from-file=ca.crt=ca.crt
```

## Configure Kubernetes

Run the `configmap.yaml`, `deployment.yaml`, and `service.yaml` files in the `configs` folder.

> Note: The `configmap.yaml` must be updated to contain a matching configuration. See Configuration for more details.

The output of these operations should be a running pod `containerssh-authconfig-$ID` and a running ClusterIP service
in the namespace `containerssh`.

## Configuration

The configuration file `config.yaml` contains settings for:
- the HTTP(s) server
  - `listen`: bind address:port
  - TLS settings such as key material, TLS version, and curves/ciphers
- kanidm settings
  - `kanidm_url`
  - `kanidm_ignore_verify`: whether to ignore certificate checks
- registry settings
  - `registry`: url to private registry hosting the base images
  - `baseimage_prefix`: prefix for baseimage
    - the final image name will be: `$baseimage_prefix-$USERNAME`

The configuration file `container_config.yaml` controls default settings for the spawned login container. Specify a ContainerSSH [KubernetesPodConfig](https://pkg.go.dev/go.containerssh.io/containerssh@v0.6.0/config#KubernetesPodConfig), which is almost identical to a Kubernetes [Pod Resource Description](https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/pod-v1/).

> Note: Several dynamic properties are automatically set/overwritten by the AuthConfig server, such as the image name, pod name, and pod environment variable `CONTAINERSSH_CONNECTIONID`.

## API Documentation

The `authconf` server uses the `containerssh` go library. 
The exposed REST API is documented at: https://containerssh.io/v0.6/reference/api/authconfig