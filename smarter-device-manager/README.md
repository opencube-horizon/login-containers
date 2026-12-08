# Smarter Device Manager

The Smarter Device Manager project from ARM [1] provides a way of injecting a list of host-specific devices into pods.
Devices are exposed as resources to nodes and can be requested by pods.

For ContainerSSH, the primary device used is the FUSE device in `/dev`. 

## Deployment

Apply both yaml configuration using `kubectl apply -f $FILENAME`.

> Note: For systems with Pod Security Standards (such as Talos), you may need to lagbel the `device-manager` namespace as privileged.
> For Talos, run: `kubectl label ns device-manager pod-security.kubernetes.io/enforce=privileged`

> Note: The device manager pod is only launched after annotating a node with:
> 
> ```shell
> kubectl label node $NODE smarter-device-manager=enabled 
> ```

After that, the pod will get started. Wait for some moments, then the `smarter-devices/$DEVICE` resource, as configured 
in the  `sdm-config.yaml`, will appear in `kubectl describe node $NODE`.

## Sources

[1] https://gitlab.com/arm-research/smarter/smarter-device-manager