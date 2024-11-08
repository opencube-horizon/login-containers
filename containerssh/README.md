# ContainerSSH

This folder contains the image and k8s configs for the actual ContainerSSH binary.

## Build the ContainerSSH image
- this is necessary as the pre-built images only contain amd64 builds
- go to `containerssh/image` and follow the README there
 
## Create a host-key
- either create one using `openssl genrsa` and create a k8s secret using the `hostkey-secret.yaml` file in `containerssh/configs`
- or create the secret directly using `openssl genrsa | kubectl -n containerssh create secret generic containerssh-hostkey --from-file=host.key=/dev/stdin`


## Create k8s service account
- run the `service-account.yaml` file in the `containerssh/configs` folder
- this service account is responsible for managing login container pods in the `containerssh-guests` namespace

## Deploy
Run the `configmap.yaml`, `deployment.yaml`, and `service.yaml` files

The last step will launch the `containerssh`. It currently exposes port 32222 per node using a NodePort service. 