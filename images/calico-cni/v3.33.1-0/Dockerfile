# https://github.com/projectcalico/calico/blob/v3.33.1/docker/calico/Dockerfile
# https://github.com/projectcalico/calico/blob/v3.33.1/third_party/cni-plugins/Dockerfile

ARG \
  VERSION=3.33.1 \
  HASH=286941bc638e4a07585d6631804b3efd9815ed2561cb6b73575f6b6f654bb456 \
  GIT_REVISION=d95e175f6be5a0e8ed29645ac8faedf08bd800e7 \
  # https://github.com/projectcalico/calico/blob/v3.33.1/metadata.mk#L75
  # https://github.com/projectcalico/flannel-cni-plugin/tree/v1.2.0-flannel2-go1.22.7
  FLANNEL_VERSION=5a977558e9fbbf93ff7ba927847fbca194e02416 \
  #
  # https://github.com/projectcalico/calico/blob/v3.33.1/metadata.mk#L74
  # Unlike Calico, which only ships host-local, portmap, loopback and tuning,
  # all the built plugins are shipped, so that bandwidth is included. K0s uses
  # it in its CNI config: https://github.com/k0sproject/k0s/issues/8847
  CNI_PLUGINS_VERSION=268232e54c89bae2bf2b1548e03ff183a7a6f9e9 \
  CNI_PLUGINS_HASH=5d2b4e4fe60fecb19a4163b7471fb1cebb614bfafad9b50dc861a33deb05727f

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS build-base
RUN apk add --no-cache git


FROM build-base AS builder
ARG VERSION HASH
WORKDIR /go/src/calico
RUN --mount=type=tmpfs,target=/tmp \
  set -euo pipefail \
  && wget -qO /tmp/sources.tar.gz https://github.com/projectcalico/calico/archive/refs/tags/v$VERSION.tar.gz \
  && { echo $HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1 \
  && find . -type f -exec stat -c '%Y' {} \; | sort -n -u | tail -1 >/tmp/source-date-epoch \
  && read -r SOURCE_DATE_EPOCH </tmp/source-date-epoch \
  && touch -d "@$SOURCE_DATE_EPOCH" /tmp/source-date-epoch \
  && mv -T /tmp/source-date-epoch .source-date-epoch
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
  # https://github.com/projectcalico/calico/blob/v3.33.1/lib.Makefile#L274-L276
  && LDFLAGS="$LDFLAGS -X github.com/projectcalico/calico/pkg/buildinfo.BuildDate=$(date -u -d @$SOURCE_DATE_EPOCH +'%FT%T%z')" \
  && LDFLAGS="$LDFLAGS -X github.com/projectcalico/calico/pkg/buildinfo.GitRevision=$GIT_REVISION" \
  && go build \
    -mod=readonly -trimpath -buildvcs=false \
    -ldflags "$LDFLAGS" \
    -o /out/usr/bin/calico \
    ./cmd/calico

# The combined binary acts as the IPAM plugin when invoked as calico-ipam.
RUN ln -s calico /out/usr/bin/calico-ipam


FROM build-base AS flannel-cni-plugin
RUN apk add --no-cache bash

ARG FLANNEL_VERSION
WORKDIR /go/src/flannel-cni-plugin
RUN git -C .. -c advice.detachedHead=false clone --revision $FLANNEL_VERSION https://github.com/projectcalico/flannel-cni-plugin.git
RUN go mod download

ARG TARGETARCH
RUN --mount=type=cache,id=calico-gocache-$TARGETARCH,target=/root/.cache/go-build \
  --network=none \
  GOARCH=$TARGETARCH TAG=$FLANNEL_VERSION EXTRA_LDFLAGS=-s scripts/build_flannel.sh


FROM build-base AS cni-plugins
RUN apk add --no-cache make bash

ARG CNI_PLUGINS_VERSION CNI_PLUGINS_HASH
WORKDIR /go/src/cni-plugins
RUN --mount=type=tmpfs,target=/tmp \
  wget -qO /tmp/sources.tar.gz https://github.com/containernetworking/plugins/archive/$CNI_PLUGINS_VERSION.tar.gz \
  && { echo $CNI_PLUGINS_HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1
# Upstream vendors its dependencies and build_linux.sh builds with -mod=vendor.

ARG TARGETARCH
RUN --mount=type=cache,id=calico-gocache-$TARGETARCH,target=/root/.cache/go-build \
  --network=none \
  export GOARCH=$TARGETARCH \
  && export CGO_ENABLED=0 \
  && export GOFLAGS='-trimpath -buildvcs=false' \
  && ./build_linux.sh \
    -ldflags "-s -w -X github.com/containernetworking/plugins/pkg/utils/buildversion.BuildVersion=$CNI_PLUGINS_VERSION"


FROM scratch
LABEL org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/projectcalico/calico"
COPY --from=builder /out/ /
COPY --from=flannel-cni-plugin /go/src/flannel-cni-plugin/dist/flannel-* /opt/cni/bin/flannel
COPY --from=cni-plugins /go/src/cni-plugins/bin/* /opt/cni/bin/
ENV PATH=/usr/bin:/opt/cni/bin
WORKDIR /opt/cni/bin
ENTRYPOINT ["/usr/bin/calico"]
CMD ["component", "cni", "install"]
