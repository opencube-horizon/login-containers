# User Onboarding

## Kanidm
create user account, group, add SSH key

## Kubernetes
Each cluster user needs to be confined to a subset of allowed namespaces for a subset of allowed actions. Use [[Concepts/Kubernetes/Concepts/Role|Roles]] and [[Concepts/Kubernetes/Concepts/Role Binding|Role Bindings]] to implement this.

https://www.baeldung.com/ops/kubernetes-kubectl-add-users
### Flow
1. user
	1. creates private SSL key, creates [[Certificate Signing Request]] (CSR)
	2. CSR contains desired group and use case
	3. user uses default cluster access to submit CSR
2. administrator
	1. checks CSR for plausibility
	2. creates namespace(s) for user (and potentially group)
	3. creates ClusterRoleBinding of OpenCUBE ClusterRole to said user
	4. approves the CSR
3. user
	1. fetches the certificate from the granted CSR
	2. creates kubeconfig
	3. connects to cluster

### Default config
Distributed to all users by default
Only allows two actions: `get` and `create` against the `CertificateSigningRequest` resource in API Group `certifiactes.k8s.io/v1`
`get` is necessary to fetch approved certificate.
Lack of `list` prevents leak of other CSRs (although they would not contain critical information as the private key never leaves the user).

### OpenCUBE ClusterRole

This cluster role determines what any user can and cannot do. It must therefore:
- include enough to be useful
- must be updated in case of cluster modification
	- e.g. Volcano adds new resources, which must be considered
- *exclude* what must not be done
	- e.g. access to VNI resources, CSRs, blanko ServiceAccounts, etc.

Note: ClusterRoles exist on the whole cluster, but must be bound. This ClusterRoleBinding can be limited to individual namespaces.
Alternatively, individual roles for users can be user, but require more work. The ClusterRole approach _should_ allow for one ClusterRole for all (regular) users


### Persistent Home

Needs Persistent Volume Claim. Adjust and apply `home-pvc.yaml`.