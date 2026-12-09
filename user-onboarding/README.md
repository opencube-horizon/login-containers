# User Onboarding

## Kanidm
Follow the usual user onboarding.

## Kubernetes
Each cluster user needs to be confined to a subset of allowed namespaces for a subset of allowed actions. Use [[Concepts/Kubernetes/Concepts/Role|Roles]] and [[Concepts/Kubernetes/Concepts/Role Binding|Role Bindings]] to implement this.

### OpenCUBE ClusterRole

This cluster role determines what any user can and cannot do. It must therefore:
- include enough to be useful
- must be updated in case of cluster modification
	- e.g. Volcano adds new resources, which must be considered
- *exclude* what must not be done
	- e.g. access to VNI resources, CSRs, blanko ServiceAccounts, etc.

Note: ClusterRoles exist on the whole cluster, but must be bound. This ClusterRoleBinding can be limited to individual namespaces.
Alternatively, individual roles for users can be user, but require more work. The ClusterRole approach _should_ allow for one ClusterRole for all (regular) users

```bash
kubectl apply -f opencube-default-cr.yaml
```

Check permissions:

```bash
kubectl auth can-i --list --namespace=ns-$K8S_USERNAME
kubectl auth can-i --list --namespace=ns-group-$K8S_GROUPNAME
```

### Create ClusterRoleBindings for Groups

Run the following script:

```bash
K8S_GROUPS=(tum hpe ecmwf kth smd sipearl wp2 wp3 wp4 wp5)
for GROUP in "${K8S_GROUPS[@]}"; do
  kubectl create namespace ns-group-$GROUP
  kubectl create rolebinding \
    "opencube-$GROUP-rb" \
    --clusterrole="opencube-default-cr" \
    --group="oidc:$GROUP" \
    --namespace="ns-group-$GROUP"
done
```

> Note: This needs to be run for every new group.

### ClusterRoleBindings for Users
The `K8S_ID` refers to the UID of the kanidm user. The `K8S_USERNAME` can in principle be anything, but should most sensibly refer to the `spn` / "human-readable username" of the kanidm user. 
