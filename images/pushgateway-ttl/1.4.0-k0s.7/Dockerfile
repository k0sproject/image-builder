# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2026 k0s authors

ARG \
  VERSION=1.4.0 \
  REVISION=007ba874bead1b9ad2253d89e3adeb16a73fd012 \
  BUILDER_IMAGE=docker.io/library/golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d

FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS build-base
ENV GOTOOLCHAIN=local GOTELEMETRY=off
WORKDIR /go/src/pushgateway


FROM build-base AS sources
ARG REVISION
RUN apk add --no-cache git
RUN --mount=source=patches,target=/run/patches,ro \
  --mount=source=src,target=/run/src,ro \
  git -C .. -c advice.detachedHead=false clone --revision $REVISION --depth 1 https://github.com/prometheus/pushgateway.git \
  && git apply /run/patches/*.patch \
  && cp -r /run/src/. . \
  && go mod vendor
RUN --mount=type=tmpfs,target=/root/.cache \
  --mount=type=tmpfs,target=/tmp \
  --network=none \
  CGO_ENABLED=0 go test ./storage


FROM build-base AS build
ARG TARGETARCH VERSION REVISION SOURCE_DATE_EPOCH
RUN --mount=from=sources,source=/go/src/pushgateway,target=/go/src/pushgateway,ro \
  --mount=type=cache,id=pushgateway-go-cache-$TARGETARCH,target=/root/.cache/go-build \
  --mount=type=tmpfs,target=/tmp \
  --network=none \
  CGO_ENABLED=0 \
  GOARCH=$TARGETARCH \
  go build -trimpath -buildvcs=false \
    # https://github.com/prometheus/pushgateway/blob/v1.4.0/.promu.yml#L9-L14
    -ldflags="-s -w \
      -X github.com/prometheus/common/version.Version=$VERSION \
      -X github.com/prometheus/common/version.Revision=$REVISION \
      -X github.com/prometheus/common/version.Branch=HEAD \
      -X github.com/prometheus/common/version.BuildUser=pushgateway-ttl@image-builder.k0sproject.io \
      -X github.com/prometheus/common/version.BuildDate=$(date -u -d @$SOURCE_DATE_EPOCH +%Y%m%d-%H:%M:%S)" \
    -o /pushgateway


FROM build-base AS baselayout
RUN install -d -m 1777 /opt/stage/tmp \
  && install -d -m 0700 /opt/stage/root
COPY files/rootfs/ /opt/stage/


FROM scratch
ARG VERSION
LABEL org.opencontainers.image.title="Pushgateway with TTL for k0s" \
  org.opencontainers.image.vendor=k0sproject \
  org.opencontainers.image.source=https://github.com/k0sproject/image-builder \
  org.opencontainers.image.licenses=Apache-2.0 \
  org.opencontainers.image.url=https://github.com/prometheus/pushgateway \
  org.opencontainers.image.version="$VERSION"

COPY --from=baselayout /opt/stage/ /
COPY --from=build /pushgateway /bin/pushgateway
USER 65534:65534

EXPOSE 9091
ENTRYPOINT ["/bin/pushgateway"]
