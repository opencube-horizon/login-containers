#!/usr/bin/bash

SYSTEM_NAME="containerssh-auth"
DNSNAME=containerssh-authconfig-service
DNSNAME2="$DNSNAME".containerssh
DNSNAME3="$DNSNAME2".svc.cluster.local

SUBJECT="/C=FR/ST=Auvergne-Rhone-Alpes/L=Grenoble/O=OpenCUBE"
#SUBJECT="/C=DE/ST=Bavaria/L=Garching/O=CAPS"
CANAME=ca
CERTNAME=cert

CA_CN="ContainerSSH Auth Root CA"
CERT_CN="ContainerSSH Auth Cert"

OUTPATH="./keys/$SYSTEM_NAME"
mkdir --parents $OUTPATH
cd $OUTPATH || exit

# generate aes encrypted private key
openssl genrsa -aes256 -out $CANAME.key 4096

# create certificate, 1826 days = 5 years
openssl req -x509 -new -nodes -key $CANAME.key -sha256 -days 1826 -out $CANAME.crt \
    -subj "/CN=$CA_CN""$SUBJECT"

# create certificate for service

openssl req -new -nodes -out $CERTNAME.csr -newkey rsa:4096 -keyout $CERTNAME.key \
    -subj "/CN=$CERT_CN""$SUBJECT"

# create a v3 ext file for SAN properties
cat > $CERTNAME.v3.ext << EOF
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage = digitalSignature, nonRepudiation, keyEncipherment, dataEncipherment
subjectAltName = @alt_names
[alt_names]
DNS.1 = $DNSNAME
DNS.2 = $DNSNAME2
DNS.3 = $DNSNAME3
EOF

openssl x509 -req -in $CERTNAME.csr -CA $CANAME.crt -CAkey $CANAME.key -CAcreateserial \
    -out $CERTNAME.crt -days 730 \
    -sha256 -extfile $CERTNAME.v3.ext

cp "$CERTNAME.crt" "$CERTNAME.pem"
cat "$CANAME.crt" >> "$CERTNAME.pem"