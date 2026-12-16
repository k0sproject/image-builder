# SPDX-FileCopyrightText: 2026 k0s authors
# SPDX-License-Identifier: Apache-2.0

# The upstream etcd image is distroless and has no shell, but k0smotron drives
# etcd through shell init/entrypoint scripts. So take the upstream binaries and
# put them on a minimal Alpine root file system that has just what those
# scripts need: bash and the busybox userland.

ARG \
  ETCD_IMAGE=gcr.io/etcd-development/etcd:v3.6.17@sha256:f84fa13db51b1458a5a51d7eb3fa303c179dd28f5d337935418a5bae4a305e5f \
  ALPINE_IMAGE=docker.io/library/alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

FROM $ETCD_IMAGE AS upstream


FROM $ALPINE_IMAGE AS build-baselayout
RUN mkdir -p -- /opt/stage/etc/apk \
  && cp -a /etc/apk/repositories /etc/apk/keys /opt/stage/etc/apk \
  && apk add --no-interactive --root /opt/stage --initdb \
    alpine-release \
    ca-certificates-bundle \
    busybox \
    bash \
  && rm -r /opt/stage/etc/apk/repositories /opt/stage/var/cache
# Setup the temp folder as well as the users.
RUN install -d -m 1777 /opt/stage/tmp \
  && printf '%s\n' 'root:x:0:0:root:/:/sbin/nologin' 'etcd:x:1001:1001:etcd:/:/sbin/nologin' >/opt/stage/etc/passwd \
  && printf '%s\n' 'root:x:0:' 'etcd:x:1001:' >/opt/stage/etc/group


FROM scratch
LABEL org.opencontainers.image.title="etcd" \
  org.opencontainers.image.vendor=k0sproject \
  org.opencontainers.image.source=https://github.com/k0sproject/image-builder \
  org.opencontainers.image.licenses=Apache-2.0 \
  org.opencontainers.image.url=https://github.com/etcd-io/etcd \
  org.opencontainers.image.version=v3.6.17

ENV PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

COPY --from=build-baselayout /opt/stage /

# k0smotron only uses etcd and etcdctl, so leave out etcdutl.
COPY --from=upstream /usr/local/bin/etcd /usr/local/bin/etcdctl /usr/local/bin/

USER 1001:1001

EXPOSE 2379 2380
ENTRYPOINT ["/usr/local/bin/etcd"]
