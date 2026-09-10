#!/usr/bin/env bash

function add_group() {
	local group="$1"
	kubectl create namespace "ns-group-$group"
	kubectl create rolebinding \
	  "opencube-$group-rb" \
	  --clusterrole="opencube-default-cr" \
	  --group="oidc:$group" \
	  --namespace="ns-group-$group"
}

function add_person() {
	local person_name="$1"
	local person_uuid="$2"

	kubectl create namespace "ns-$person_name"

	# Regular Account
	kubectl create rolebinding \
	  "opencube-$person_name-rb" \
	  --clusterrole="opencube-default-cr" \
	  --user="oidc:$person_uuid" \
	  --namespace="ns-$person_name"

	kubectl create clusterrolebinding \
	  "opencube-$person_name-crb" \
	  --clusterrole="opencube-default-cluster-cr" \
	  --user="oidc:$person_uuid" \
	  --namespace="ns-$person_name"

	# Service Account
	kubectl apply -f - <<EOF
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: containerssh
  namespace: ns-$person_name
automountServiceAccountToken: false
EOF

	kubectl create rolebinding \
	  "opencube-$person_name-sa-rb" \
	  --clusterrole="opencube-default-cr" \
	  --serviceaccount="ns-$person_name"":containerssh" \
	  --namespace="ns-$person_name"

	kubectl create clusterrolebinding \
	  "opencube-$person_name-sa-crb" \
	  --clusterrole="opencube-default-cluster-cr" \
	  --serviceaccount="ns-$person_name"":containerssh" \
	  --namespace="ns-$person_name"

	# Login Container Home PVC
	kubectl apply -f - <<EOF
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: pvc-home-directory
  namespace: ns-$person_name
spec:
  accessModes:
    - ReadWriteMany
  volumeMode: Filesystem
  resources:
    requests:
      storage: 64Gi
  storageClassName: csi-cephfs-sc
EOF
}

readarray -t persons < <(kanidm person list --output json |jq -c '.[]|{uuid, name}')

groups=(tum hpe ecmwf kth smd sipearl wp2 wp3 wp4 wp5)

for group in "${groups[@]}"; do
	add_group "$group"
done

echo "${persons[@]}"
for person in "${persons[@]}"; do
	name=$(echo "$person" |jq -r '.name[0]')
	uuid=$(echo "$person" |jq -r '.uuid[0]')
	# groups=$(echo "$person"|jq -rc '.memberof[]')
	# readarray -t groups < <(echo "$person"|jq -rc '.memberof[]|select(contains('"$group_filter"'))')
	add_person "$name" "$uuid"
done