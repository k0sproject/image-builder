# https://github.com/projectcalico/calico/blob/v3.31.7/node/Dockerfile.amd64

ARG \
  VERSION=3.31.7 \
  HASH=bd485c80f8bfec1428f3d8a94dae6e52d4c44412f95aaf8d140433fa1f6850a7 \
  GIT_REVISION=94bd1d5b0e04459d4d1c83653e0335a9201248b8 \
  IPSET_VERSION=7.24 \
  IPSET_HASH=18ccb49bd38083f0556b11e1d17f43791c52a2b094c9a500b6f770796b17e8e70c3860a628eac2252eb672b1fc9de734d3a0e0823d61dd9be7b4188adc6dd214 \
  # https://github.com/projectcalico/calico/blob/v3.31.7/metadata.mk#L45
  BIRD_COMMIT=9111ec3c3ff3e769727a5940d3d829a0be8b5201 \
  BIRD_HASH=5aaf11e2f0ba3c44cdf27746c0b5da631befd67636579ff5e2ac65b144bee0b3 \
  ALPINE_IMAGE=docker.io/library/alpine:3.24.4 \
  BUILDER_IMAGE=docker.io/library/golang:1.27.4-alpine3.24 \
  IPTABLES_VERSION=1.8.11 \
  # https://github.com/projectcalico/calico/blob/v3.31.7/metadata.mk#L75-L76
  NFTABLES_VERSION=1.1.1 \
  NFTABLES_HASH=6358830f3a64f31e39b0ad421d7dadcd240b72343ded48d8ef13b8faf204865a

FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS builder
RUN apk add --no-cache git

ARG VERSION HASH
WORKDIR /go/src/calico
RUN --mount=from=patches,target=/run/patches,ro \
  --mount=type=tmpfs,target=/tmp \
  set -euo pipefail \
  && wget -qO /tmp/sources.tar.gz https://github.com/projectcalico/calico/archive/refs/tags/v$VERSION.tar.gz \
  && { echo $HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1 \
  && find . -type f -exec stat -c '%Y' {} \; | sort -n -u | tail -1 >/tmp/source-date-epoch \
  && read -r SOURCE_DATE_EPOCH </tmp/source-date-epoch \
  && touch -d "@$SOURCE_DATE_EPOCH" /tmp/source-date-epoch \
  && mv -T /tmp/source-date-epoch .source-date-epoch \
  && git apply /run/patches/*.patch
RUN go mod download

ARG TARGETARCH GIT_REVISION
RUN --mount=type=cache,id=calico-gocache-$TARGETARCH,target=/root/.cache/go-build \
  --network=none \
  read -r SOURCE_DATE_EPOCH <.source-date-epoch \
  && export SOURCE_DATE_EPOCH \
  && export GOARCH=$TARGETARCH \
  && export CGO_ENABLED=0 \
  && LDFLAGS='-s -w' \
  && LDFLAGS="$LDFLAGS -X github.com/projectcalico/calico/pkg/buildinfo.Version=v$VERSION" \
  # https://github.com/projectcalico/calico/blob/v3.31.7/lib.Makefile#L224
  && LDFLAGS="$LDFLAGS -X github.com/projectcalico/calico/pkg/buildinfo.BuildDate=$(date -u -d @$SOURCE_DATE_EPOCH +'%FT%T%z')" \
  && LDFLAGS="$LDFLAGS -X github.com/projectcalico/calico/pkg/buildinfo.GitRevision=$GIT_REVISION" \
  && go build \
    -mod=readonly -trimpath -buildvcs=false \
    -ldflags "$LDFLAGS" \
    -o . \
    ./node/cmd/calico-node ./node/cmd/mountns \
  && chmod u+s mountns

FROM $ALPINE_IMAGE AS ipset
RUN apk add --no-cache \
  build-base pkgconf curl \
  libmnl-dev libmnl-static

ARG IPSET_VERSION IPSET_HASH
RUN curl -sSLo ipset.tar.bz2 "http://ipset.netfilter.org/ipset-$IPSET_VERSION.tar.bz2" \
  && { echo $IPSET_HASH ipset.tar.bz2 | sha512sum -c -; } \
  && mkdir -p /src/ipset && tar xf "ipset.tar.bz2" --strip-components=1 -C /src/ipset \
  && rm -- "ipset.tar.bz2"

WORKDIR /src/ipset
RUN printf '#!/usr/bin/env sh\nexec cc -static "$@"\n' >/src/cc-static && chmod +x /src/cc-static
RUN CC=/src/cc-static CFLAGS=-static LDFLAGS=-static ./configure --enable-static --disable-shared --with-kmod=no
RUN make && strip src/ipset
RUN make install
# Just a sanity check that it's not segfaulting
RUN ipset -h


FROM --platform=$BUILDPLATFORM $ALPINE_IMAGE AS bird-sources
ARG BIRD_COMMIT BIRD_HASH
WORKDIR /bird
RUN --mount=type=tmpfs,target=/tmp \
  wget -qO /tmp/sources.tar.gz https://github.com/projectcalico/bird/archive/$BIRD_COMMIT.tar.gz \
  && sha256sum -b /tmp/sources.tar.gz \
  && { echo $BIRD_HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1


FROM $ALPINE_IMAGE AS bird
RUN apk add --no-cache gcc musl-dev make autoconf flex bison linux-headers
RUN --mount=from=bird-sources,source=/bird,target=/run/stage/bird,ro \
  --mount=type=tmpfs,target=/bird \
  --network=none \
  cp -a /run/stage/bird / \
  && cd /bird \
  && export ARCH=$(uname -m) \
  && export MAKEFLAGS='-j -O' \
  && DIST=dist OBJ=obj sh -x ./create_binaries.sh \
  && find dist/ -type f -mindepth 2 -maxdepth 2 -exec strip '{}' ';' \
  && mkdir /dist \
  && find dist/ -type f -mindepth 2 -maxdepth 2 -exec mv '{}' /dist ';'


# Build iptables
FROM $ALPINE_IMAGE AS iptables
ARG IPTABLES_VERSION

RUN apk add build-base curl pkgconf \
	linux-headers \
	libmnl-dev libmnl-static \
	libnftnl-dev

RUN curl --proto '=https' --tlsv1.2 -L https://www.netfilter.org/projects/iptables/files/iptables-$IPTABLES_VERSION.tar.xz \
	| tar -C / -Jx

ARG TARGET_OS
# -D__UAPI_DEF_ETHHDR is required to build on musl.
# If this CFLAG isn't defined, itpables will define it in include/xtables.h
# and will have a conflict with musl, which defines it in
# /usr/include/netinet/if_ether.h
RUN cd /iptables-$IPTABLES_VERSION && \
  CFLAGS="-Os -D__UAPI_DEF_ETHHDR=0" ./configure --sysconfdir=/etc --enable-static --disable-shared --without-kernel --disable-devel

RUN make -j$(nproc) -C /iptables-$IPTABLES_VERSION LDFLAGS=-all-static
RUN make -j$(nproc) -C /iptables-$IPTABLES_VERSION install

RUN strip /usr/local/sbin/xtables-legacy-multi
RUN strip /usr/local/sbin/xtables-nft-multi
RUN scanelf -Rn /usr/local && file /usr/local/sbin/*


# Build nftables
FROM --platform=$BUILDPLATFORM $ALPINE_IMAGE AS nftables-sources
RUN apk add --no-cache git

ARG NFTABLES_VERSION NFTABLES_HASH
WORKDIR /nftables
RUN --mount=from=nftables-patches,target=/run/patches,ro \
  --mount=type=tmpfs,target=/tmp \
  set -euo pipefail \
  && wget -qO /tmp/sources.tar.xz https://www.netfilter.org/projects/nftables/files/nftables-$NFTABLES_VERSION.tar.xz \
  && { echo $NFTABLES_HASH /tmp/sources.tar.xz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.xz --strip-components=1 \
  && git apply /run/patches/*.patch


FROM $ALPINE_IMAGE AS nftables
RUN apk add --no-cache build-base pkgconf file \
	linux-headers \
	gmp-dev gmp-static \
	jansson-dev jansson-static \
	libmnl-dev libmnl-static \
	libnftnl-dev

# Same configure flags as Calico's RPM build: JSON output is required by
# knftables, the interactive CLI isn't used.
# https://github.com/projectcalico/calico/blob/v3.31.7/hack/rpms/nftables/nftables.spec#L45
RUN --mount=from=nftables-sources,source=/nftables,target=/run/stage/nftables,ro \
  --mount=type=tmpfs,target=/nftables \
  --network=none \
  set -euo pipefail \
  && cp -a /run/stage/nftables / \
  && cd /nftables \
  # https://github.com/projectcalico/calico/blob/v3.31.7/hack/rpms/nftables/nftables.spec#L45
  && ./configure --disable-man-doc --with-json --without-cli --enable-static --disable-shared \
  && make -j$(nproc) LDFLAGS=-all-static \
  && strip src/nft \
  && file src/nft | tee /dev/stderr | grep -q 'static-pie linked' \
  && mkdir /dist \
  && mv src/nft /dist/

FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS iptables-wrapper
RUN apk add --no-cache patch make

ARG IPTABLES_WRAPPER_VERSION=06cad2ec6cb5ed0945b383fb185424c0a67f55eb
ARG IPTABLES_WRAPPER_HASH=fde9ccd22b337fd297180cd21938c0a82030187fc29aabb6800472295d62752a

WORKDIR /go/src/iptables-wrapper
RUN --mount=type=tmpfs,target=/tmp \
  wget -qO /tmp/sources.tar.gz https://github.com/kubernetes-sigs/iptables-wrappers/archive/$IPTABLES_WRAPPER_VERSION.tar.gz \
  && { echo $IPTABLES_WRAPPER_HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1
RUN go mod download

ARG TARGETARCH
RUN --mount=source=files,target=/run/stage/files,ro \
  --mount=type=tmpfs,target=/go/iptables-wrapper/bin \
  --mount=type=cache,id=calico-gocache-$TARGETARCH,target=/root/.cache/go-build \
  --network=none \
  set -euo pipefail \
  && patch </run/stage/files/iptables-wrapper.patch \
  && GOARCH="$TARGETARCH" make build \
  && mv bin/iptables-wrapper .

# Build the image based on alpine
FROM $ALPINE_IMAGE
LABEL org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/projectcalico/calico"
ARG TARGETARCH

# Pinned upgrades for the packages on which the base image lags behind its
# package repository. Drop each one once the base image ships that version.
RUN apk add --no-cache \
  apk-tools=3.0.11-r0 libapk=3.0.11-r0 libcrypto3=3.5.10-r0 libssl3=3.5.10-r0 zlib=1.4-r0 \
  busybox=1.37.0-r32 busybox-binsh=1.37.0-r32 ssl_client=1.37.0-r32 \
  bash iputils iproute2 conntrack-tools runit ca-certificates

# Copy the calico-node binary from the builder image
COPY --from=builder /go/src/calico/calico-node /usr/bin/calico-node
COPY --from=builder /go/src/calico/mountns /usr/bin/mountns

COPY --from=ipset /usr/local/sbin/ipset /usr/sbin/ipset
COPY --from=ipset /src/ipset/ChangeLog /usr/share/doc/ipset/ChangeLog

# Copy the config etc filesystem from builder
COPY --from=builder /go/src/calico/node/filesystem/ /
COPY --from=builder /go/src/calico/confd/etc/ /etc/

# Change permissions to make confd templates and output available in /etc/calico
# to all container users.
RUN chgrp -R 0 /etc/calico && \
    chmod -R g=u /etc/calico

COPY --from=bird /dist/* /bin/

# Copy iptables and wrappers
COPY --from=iptables \
  /usr/local/sbin/xtables-* \
  /usr/local/sbin/iptables* \
  /usr/local/sbin/ip6tables* \
  /sbin/
RUN --mount=from=iptables-wrapper,source=/go/src/iptables-wrapper,target=/run/stage/iptables-wrapper,ro \
  cp -a /run/stage/iptables-wrapper/iptables-wrapper-installer.sh /run/stage/iptables-wrapper/iptables-wrapper / \
  && /iptables-wrapper-installer.sh

COPY --from=nftables /dist/nft /usr/sbin/nft

RUN echo "hosts: files dns" > /etc/nsswitch.conf

ENV SVDIR=/etc/service/enabled
CMD ["start_runit"]
