# OIDC

## System Configuration

Use the following commands to create a public OAuth2-Client in kanidm and create the correct scopes and claims for it.

```bash
export KANIDM_NAME="oauth2_provisioner@idm.horizon-opencube.eu" 

kanidm system oauth2 create-public kubernetes "Kubernetes Login" https://horizon-opencube.eu
kanidm system oauth2 enable-localhost-redirects kubernetes

KANIDM_GROUPS=("hpe" "tum" "ecmwf" "smd" "sipearl" "kth" "wp2" "wp3" "wp4" "wp5")
for GROUP in "${KANIDM_GROUPS[@]}"; do
	kanidm system oauth2 update-scope-map kubernetes "$GROUP" openid
	kanidm system oauth2 update-claim-map kubernetes roles "$GROUP" "$GROUP"
done

unset KANIDM_NAME
```

> Note: The scopes and claims need to be added for each new group!


Next, apply `auth-talos.yaml` (a Talos 1.15 `KubeAuthenticationConfig` document; the issuer URL must equal
the `iss` Kanidm puts in its tokens, i.e. without a port) to all API server nodes:

```bash
NODES=(10.97.7.1 10.97.7.2 10.97.7.3)
for NODE in "${NODES[@]}"; do
	talosctl -n "$NODE" patch machineconfig --patch @auth-talos.yaml
done
```

The `kube-apiserver`s will restart, which will take a small while. The talos node itself will stay up.

## User Configuration

Locally install [`krew`](https://krew.sigs.k8s.io/) by following the official guide.
Install `oidc-login` using krew:
```bash
kubectl krew install oidc-login
```

Create a user `oidc` (you can change the name if you want) and point it to kanidm:
```bash
kubectl config set-credentials oidc \
	--exec-api-version=client.authentication.k8s.io/v1 \
	--exec-interactive-mode=Never \
	--exec-command=kubectl \
	--exec-arg=oidc-login \
	--exec-arg=get-token \
	--exec-arg="--oidc-issuer-url=https://idm.horizon-opencube.eu/oauth2/openid/kubernetes" \
	--exec-arg="--oidc-client-id=kubernetes" \
	--exec-arg="--skip-open-browser"
```

Create a context:

```bash
kubectl config set-context oidc@virtual-talos \
	--user oidc \
	--cluster virtual-talos \
	--namespace ns-pfriese
```

Lastly, set it as the current context:

```bash
kubectl config use-context oidc@virtual-talos
```

You should now be able to log in:

```bash
% kubectl --user oidc --cluster virtual-talos auth whoami
Please visit the following URL in your browser: http://localhost:8000/
[.. do the things in the browser ..]
ATTRIBUTE   VALUE
Username    oidc:f5b3a7ad-ecee-426f-b7b7-1c62c2706216
Groups      [oidc:tum oidc:wp2 oidc:wp3 oidc:wp4 system:authenticated]
```