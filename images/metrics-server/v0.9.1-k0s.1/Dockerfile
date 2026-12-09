ARG \
  VERSION=v0.9.1+k0s.1 \
  REVISION=550205bb75d8997b3d61d55f3972c302cede0545 \
  BUILDER_IMAGE=docker.io/library/golang:1.27.5-alpine3.25@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d \
  DISTROLESS_BASEIMAGE=gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5


FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS build-base
# Go 1.27 backs encoding/json by the new v2 implementation, which corrupts
# the OpenAPI v2 spec served by metrics-server and breaks the kube-apiserver's
# OpenAPI aggregation. Opt out and keep the v1 implementation for now.
# https://github.com/kubernetes-sigs/metrics-server/issues/1868
# https://go.dev/doc/go1.27#jsonv2
ENV GOTOOLCHAIN=local GOTELEMETRY=off GOEXPERIMENT=nojsonv2
WORKDIR /go/src/metrics-server


FROM build-base AS sources
ARG REVISION
RUN apk add --no-cache git
RUN --mount=source=patches,target=/run/patches,ro \
  git -C .. -c advice.detachedHead=false clone --revision $REVISION https://github.com/kubernetes-sigs/metrics-server.git \
  && git apply /run/patches/*.patch
RUN go mod download


FROM build-base AS build
ARG TARGETARCH VERSION
RUN --mount=from=sources,source=/go/src/metrics-server,target=/go/src/metrics-server,ro \
  --mount=from=sources,source=/go/pkg/mod,target=/go/pkg/mod,ro \
  --mount=type=cache,id=metrics-server-go-cache-$TARGETARCH,target=/root/.cache/go-build \
  --mount=type=tmpfs,target=/tmp \
  --network=none \
  CGO_ENABLED=0 \
  GOARCH=$TARGETARCH \
  go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags="-s -w -X k8s.io/client-go/pkg/version.gitVersion=$VERSION" \
    -o /metrics-server \
    ./cmd/metrics-server


FROM $DISTROLESS_BASEIMAGE
LABEL org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/kubernetes-sigs/metrics-server"
COPY --from=build /metrics-server /
ENTRYPOINT ["/metrics-server"]
