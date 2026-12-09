ARG \
  VERSION=v0.9.1+k0s.0 \
  REVISION=550205bb75d8997b3d61d55f3972c302cede0545 \
  BUILDER_IMAGE=docker.io/library/golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 \
  DISTROLESS_BASEIMAGE=gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5


FROM --platform=$BUILDPLATFORM $BUILDER_IMAGE AS build-base
ENV GOTOOLCHAIN=local GOTELEMETRY=off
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
