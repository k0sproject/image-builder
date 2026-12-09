# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2026 k0s authors

ARG BUILDER_IMAGE=docker.io/library/golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d

ARG \
  VERSION=1.15.0 \
  REVISION=a6fde3fe339c6ec848447e11cc9796be8c97b4e0

FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS build-base
ENV GOTOOLCHAIN=local GOTELEMETRY=off
WORKDIR /go/src/coredns


FROM build-base AS sources
ARG REVISION
RUN apk add --no-cache git
RUN --mount=source=patches,target=/run/patches,ro \
  git -C .. -c advice.detachedHead=false clone --revision $REVISION --depth 1 https://github.com/coredns/coredns.git \
  && git apply /run/patches/*.patch
RUN go mod download


FROM build-base AS build
RUN apk add --no-cache libcap-setcap
ARG TARGETARCH REVISION
RUN --mount=from=sources,source=/go/src/coredns,target=/go/src/coredns,ro \
  --mount=from=sources,source=/go/pkg/mod,target=/go/pkg/mod,ro \
  --mount=type=cache,id=coredns-go-cache-$TARGETARCH,target=/root/.cache/go-build \
  --mount=type=tmpfs,target=/tmp \
  --network=none \
  CGO_ENABLED=0 \
  GOARCH=$TARGETARCH \
  go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags="-s -w -X github.com/coredns/coredns/coremain.GitCommit=$REVISION" \
    -o /coredns \
  && setcap cap_net_bind_service=+ep /coredns


FROM build-base AS baselayout
ARG SOURCE_DATE_EPOCH
RUN apk add --no-cache ca-certificates-bundle


FROM scratch
LABEL org.opencontainers.image.licenses="Apache-2.0" \
  org.opencontainers.image.source="https://github.com/coredns/coredns"
ARG VERSION

COPY --from=baselayout /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /coredns /coredns
USER 65532:65532

EXPOSE 53 53/udp
ENTRYPOINT ["/coredns"]
