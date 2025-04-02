# ContainerSSH AuthConfig
This folder contains the source code, k8s configuration, and container image for the custom ContainerSSH Authentication 
& Configuration bridge.

Authentication requests are handled by an external kanidm service. Configuration requests handle per-user settings such 
as persistent volumes or per-user container images.

## Build the Container Image

1. Build the code using `go build  -ldflags '-linkmode external -s -w -extldflags "--static"' -tags 'osusergo,netgo,static_build'`
   - alternatively run the `build.sh` script
2. Build the container image e.g. using buildah:

```shell
buildah build \
        --layers \
        --tag containerssh-authconfig:$TAG \
        --compress \
        --squash \
        .
```

3. Upload the container image to your private registry
    - also upload it with the `:latest` tag!

## Generate TLS Keys
The connection between ContainerSSH and the ContainerSSH AuthConfig bridge is secured via TLS to avoid sending
passwords via plaintext. For this, run the `generate_keys.sh` script, which will generate both a CA key & certificate
(which requires a passphrase!) and a client key & certificate in the folder `./keys`. Prior to running the script,
adjust it to your liking (especially with respect to the `-subj`). Do note however that the `DNS.[1-3]` fields are 
coordinated with the service names, as defined in the K8s Service. Changing these fields implies changing the DNS entry
at which the service is reachable from within the cluster.

Once you created the keys, make them available within Kubernetes: 

```shell
kubectl -n containerssh create secret tls containerssh-authconfig-cert --cert=cert.crt --key=cert.key
kubectl -n containerssh create secret generic containerssh-authconfig-ca --from-file=ca.crt=ca.crt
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