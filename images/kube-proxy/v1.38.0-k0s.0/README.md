# kube-proxy

This is k0s's [kube-proxy] image. It's an Alpine variant of what can be found in
the upstream [iptables-distroless] image, plus the `kube-proxy` executable. It
includes both iptables-legacy and iptables-nft, but no `iptables-wrapper`: As of
Kubernetes 1.38, `kube-proxy` [detects the host's iptables mode] on its own.

## Changes to upstream's dependencies

Kubernetes v1.38.0 vendors a version of `golang.org/x/net` that is flagged by
security scanners. Upstream doesn't treat such findings as vulnerabilities
unless the affected code is reachable, see its [security processes]. This image
follows suit: It only changes dependencies where `kube-proxy` actually uses the
affected code.
The Dockerfile applies the patches from `files/` and re-vendors the workspace
before building.

* `golang.org/x/net` v0.63.0 → v0.64.0, via `files/go-mod-deps.patch`  
  `kube-proxy` uses this for its HTTP/2 connections to the API server. v0.64.0
  fixes [CVE-2026-97044] and [CVE-2026-97047]. It requires
  `golang.org/x/crypto` v0.60.0. Upstream's master branch already has the same
  versions since [kubernetes#144332], but they haven't been backported to
  Kubernetes 1.38. Drop the patch once they are.

The gRPC override of the 1.37 images is not needed anymore, as Kubernetes
v1.38.0 already ships with gRPC v1.85.0.

## Go toolchain

This image is built with the same [Go version][.go-version] that upstream uses
for Kubernetes 1.38.

Notes:

* Alpine's `kmod` package depends on `/bin/sh` for its trigger scripts run at
  package installation. Hence `apk` refuses to purge `busybox`. Have a little
  nasty hack in place that fiddles with Alpine's package database to remove that
  dependency after installation, so that `busybox`, and hence the shell, can be
  purged.
* Include the `alpine-release` package, so that the image has a proper
  `/etc/os-release` file. This enables the security scanning of the Alpine
  packages. As that package depends on `alpine-keys`, which is not required
  here, pull the same trick as for the `kmod` package and remove that dependency
  as well.

[kube-proxy]: https://kubernetes.io/docs/reference/command-line-tools-reference/kube-proxy/
[iptables-distroless]: https://github.com/kubernetes/release/tree/master/images/build/distroless-iptables
[detects the host's iptables mode]: https://github.com/kubernetes/kubernetes/pull/143065
[kubernetes#144332]: https://github.com/kubernetes/kubernetes/pull/144332
[security processes]: https://github.com/kubernetes/community/blob/main/contributors/guide/security.md#what-we-do-not-treat-as-a-vulnerability
[.go-version]: https://github.com/kubernetes/kubernetes/blob/v1.38.0/.go-version
[CVE-2026-97044]: https://go.dev/issue/82374
[CVE-2026-97047]: https://go.dev/issue/82948
