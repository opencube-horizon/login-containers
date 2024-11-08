# openSUSE LEAP 15.5
FROM opensuse/leap:15.5 as builder



RUN zypper update -y \
 && zypper --non-interactive install --recommends \
    +pattern:devel_basis \
    libatomic1 \
    gcc13 gcc13-fortran gcc13-c++ \
    libstdc++6-pp \
    wget \
    git-core \
    gzip \
    libcurl-devel \
    libjson-c-devel \
    openssl-3 libopenssl3 \
    rdma-core-devel \
    libnl3-devel \
    vim \
    cmake \
    zsh \
 && zypper cc --all
RUN ldconfig
RUN update-alternatives --install /usr/bin/gcc gcc /usr/bin/gcc-13 50 \
 && update-alternatives --install /usr/bin/g++ g++ /usr/bin/g++-13 50 \
 && update-alternatives --install /usr/bin/gfortran gfortran /usr/bin/gfortran-13 50


COPY ./libfabric_monitor_build /usr/local
RUN ldconfig

WORKDIR /opt
RUN set -ex \
 && mkdir -p /opt/openmpi \
 && cd /opt/openmpi \
 && wget -O- https://download.open-mpi.org/release/open-mpi/v5.0/openmpi-5.0.3.tar.gz | tar -zx --strip-component=1
RUN cd /opt/openmpi \
 && ./configure \
    --prefix="/usr/local" \
    --enable-mpi-fortran \
    --with-ofi="/usr/local" \
    --with-libevent=internal \
    --with-pmix=internal \
    --with-hwloc=internal

RUN cd /opt/openmpi \
 && make -j \
 && make install

# make ldconfig cache OpenMPI libaries
RUN ldconfig

WORKDIR /opt
RUN mkdir -p /opt/osu \
 && cd /opt/osu \
 && wget -O- https://mvapich.cse.ohio-state.edu/download/mvapich/osu-micro-benchmarks-7.3.tar.gz | tar -zx --strip-component=1
RUN cd /opt/osu \
 && ./configure CC=mpicc CXX=mpicxx --prefix=/opt/osu_build \
 && make -j && make install


FROM aam1.caps.cit.tum.de/containerssh-baseimage:0.3 as base
FROM opensuse/leap:15.5

COPY --from=base /usr/bin/containerssh-agent /usr/bin/containerssh-agent
COPY --from=builder /usr/local /usr/local

# make ldconfig cache OpenMPI libaries
RUN ldconfig

# TODO: remove --no-gpg-checks once the mirror is up-to-date!!
RUN zypper --non-interactive --no-gpg-checks refresh \
 && zypper --non-interactive install \
    vim wget iproute2 iputils \
    openssl-3 libopenssl3 openssh \
    libatomic1 \
    libcurl-devel \
    libjson-c-devel \
    rdma-core-devel \
    libnl3-devel

# create host keys
RUN ssh-keygen -t rsa -f /etc/ssh/ssh_host_rsa_key -N "" \
 && ssh-keygen -t ecdsa -f /etc/ssh/ssh_host_ecdsa_key  -N "" \
 && ssh-keygen -t ed25519 -f /etc/ssh/ssh_host_ed25519_key  -N "" \
 && echo "        LogLevel ERROR" >> /etc/ssh/ssh_config \
 && echo "        StrictHostKeyChecking no" >> /etc/ssh/ssh_config \
 && echo "        UserKnownHostsFile=/dev/null" >> /etc/ssh/ssh_config \
 && echo "        Port=9922" >> /etc/ssh/sshd_config

# create mpiuser & ssh keys
RUN groupadd -r mpiuser -g 1000 \
  && useradd --no-log-init -r -m -b /home -g mpiuser -G mpiuser -u 1000 mpiuser

USER mpiuser
RUN  cd /home/mpiuser \
 && ssh-keygen -t rsa -N "" -f ~/.ssh/id_rsa \
 && chmod og+rX . \
 && cd .ssh \
 && cat id_rsa.pub > authorized_keys \
 && chmod 644 authorized_keys \
 && exit

COPY --from=builder /opt/osu_build /home/mpiuser/osu

USER root
RUN ulimit -c unlimited \
 && chown --recursive mpiuser /home/mpiuser/osu
