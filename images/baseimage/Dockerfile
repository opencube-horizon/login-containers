FROM localhost/containerssh-agent:0.1 AS agent

FROM opensuse/leap:15.5

RUN zypper update -y \
 && zypper --non-interactive install --recommends \
    openssh openssh-server vim sudo git iproute2 iputils perf\
 && zypper cc --all

RUN echo "%sudo ALL=(ALL:ALL) ALL" >> /etc/sudoers \
    && chmod u+w /etc/sudoers \
    && sed -i 's/^\(Defaults targetpw\)/# \1/' /etc/sudoers \
    && sed -i 's/^\(ALL   ALL=(ALL) ALL \)/# \1/' /etc/sudoers \
    && chmod u-w /etc/sudoers \
    && groupadd sudo \
    && useradd -m -G users,sudo -p "$(openssl passwd -1 containerssh)" containerssh

RUN sed -i 's/^\(PROXY_ENABLED=\).*/\1"yes"/'  /etc/sysconfig/proxy \
 && sed -i 's/^\(HTTP_PROXY=\).*/\1"http:\/\/proxy.cit.tum.de:8080"/'  /etc/sysconfig/proxy \
 && sed -i 's/^\(HTTPS_PROXY=\).*/\1"http:\/\/proxy.cit.tum.de:8080"/'  /etc/sysconfig/proxy \
 && sed -i 's/^\(NO_PROXY=\).*/\1"localhost,127.0.0.1,10.42.0.0\/16,10.43.0.0\/16,172.24.65.0\/24,.caps.cit.tum.de,.caps.in.tum.de,.cluster.local"/' /etc/sysconfig/proxy

COPY --from=agent /usr/bin/containerssh-agent /usr/bin/containerssh-agent

USER containerssh

WORKDIR /home/containerssh
ENTRYPOINT ["/usr/bin/bash"]
LABEL "org.opencontainers.image.version"="0.3.2"
#LABEL "org.opencontainers.image.source"="https://github.com/opencube-horizon/containers"
#LABEL "org.opencontainers.image.vendor"="OpenCUBE"
LABEL "org.opencontainers.image.authors"="Philipp Friese"
#LABEL "org.opencontainers.image.description"="OpenCUBE Programming Environment Base Image"
LABEL "org.opencontainers.image.base.name"="containerssh-guest-image"