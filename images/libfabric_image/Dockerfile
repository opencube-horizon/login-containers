# openSUSE LEAP 15.5
FROM aam1.caps.cit.tum.de/containerssh-baseimage:0.3

COPY ./libfabric_monitor_build/bin /usr/local/bin
COPY ./libfabric_monitor_build/include /usr/local/include
COPY ./libfabric_monitor_build/lib64 /usr/local/lib
COPY ./libfabric_monitor_build/share /usr/local/share

RUN zypper update -y \
 && zypper --non-interactive install --recommends \
    libatomic1 \
 && zypper cc --all \
 && ldconfig \
