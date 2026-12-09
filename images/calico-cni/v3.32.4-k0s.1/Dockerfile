# https://github.com/projectcalico/calico/blob/v3.32.4/cni-plugin/Dockerfile

ARG \
  VERSION=3.32.4 \
  HASH=0acdf87029d582c00083e5822f26f1de16e8b5c6917f02ff8f34df5367d321a9 \
  # https://github.com/projectcalico/calico/blob/v3.32.4/metadata.mk#L59-L62
  # Calico has FLANNEL_VERSION=main.
  # v3.32.4 was released 2026-11-11: https://github.com/projectcalico/calico/releases/tag/v3.32.4
  #
  # https://github.com/projectcalico/calico/blob/v3.32.4/cni-plugin/Makefile#L178
  # https://github.com/projectcalico/flannel-cni-plugin/commits/main/?since=2024-09-12&until=2026-11-11
  FLANNEL_VERSION=5a977558e9fbbf93ff7ba927847fbca194e02416 \
  #
  # https://github.com/projectcalico/calico/blob/v3.32.4/metadata.mk#L61
  CNI_PLUGINS_VERSION=268232e54c89bae2bf2b1548e03ff183a7a6f9e9 \
  CNI_PLUGINS_HASH=5d2b4e4fe60fecb19a4163b7471fb1cebb614bfafad9b50dc861a33deb05727f

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS build-base
RUN apk add --no-cache git


FROM build-base AS builder
ARG VERSION HASH
WORKDIR /go/src/calico
RUN --mount=from=patches,target=/run/patches,ro \
  --mount=type=tmpfs,target=/tmp \
  wget -qO /tmp/sources.tar.gz https://github.com/projectcalico/calico/archive/refs/tags/v$VERSION.tar.gz \
  && { echo $HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1 \
  && git apply /run/patches/*.patch
RUN go mod download

ARG TARGETARCH
RUN --mount=type=cache,id=calico-gocache-$TARGETARCH,target=/root/.cache/go-build \
  --network=none \
  export GOARCH=$TARGETARCH \
  && export CGO_ENABLED=0 \
  && go build \
    -mod=readonly -trimpath -buildvcs=false \
    -o /out/ \
    -ldflags "-s -w -X main.VERSION=v$VERSION" \
    ./cni-plugin/cmd/calico ./cni-plugin/cmd/install

RUN set -e \
  && cd /out \
  && ln -s calico calico-ipam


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
RUN --mount=source=patches/cni-plugins,target=/run/patches,ro \
  --mount=type=tmpfs,target=/tmp \
# https://github.com/projectcalico/calico/blob/v3.32.4/cni-plugin/Makefile#L157
  wget -qO /tmp/sources.tar.gz https://github.com/containernetworking/plugins/archive/$CNI_PLUGINS_VERSION.tar.gz \
  && { echo $CNI_PLUGINS_HASH /tmp/sources.tar.gz | sha256sum -c -; } \
  && tar xf /tmp/sources.tar.gz --strip-components=1 \
  && git apply /run/patches/*.patch
# The plugins vendor their dependencies, so re-vendor after patching go.mod.
RUN go mod vendor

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
COPY --from=builder /out/* /opt/cni/bin/
COPY --from=flannel-cni-plugin /go/src/flannel-cni-plugin/dist/flannel-* /opt/cni/bin/flannel
COPY --from=cni-plugins /go/src/cni-plugins/bin/* /opt/cni/bin/
ENV PATH=/opt/cni/bin
WORKDIR /opt/cni/bin
CMD ["/opt/cni/bin/install"]
