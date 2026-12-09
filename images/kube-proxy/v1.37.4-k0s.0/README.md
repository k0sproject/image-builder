# kube-proxy

This is k0s's [kube-proxy] image. It's an Alpine variant of what can be found in
the upstream [iptables-distroless] image, plus the `kube-proxy` executable. It
uses the new binary `iptables-wrapper`, so that it doesn't need a shell anymore.

## Changes to upstream's dependencies

Kubernetes v1.37.4 vendors some Go modules in versions that are flagged by
security scanners. Upstream doesn't treat such findings as vulnerabilities
unless the affected code is reachable, see its [security processes], and is
reluctant to bump dependencies on release branches. This image follows suit: It
only changes dependencies where upstream has that very change pending, or where
`kube-proxy` actually uses the affected code. Whatever remains flagged is
explained [below](#false-positive-security-vulnerabilities). The Dockerfile
applies the patches from `files/` and re-vendors the workspace before building.

* `google.golang.org/grpc` v1.82.1 → v1.85.0, via `files/k8s-pr-144552.patch`  
  <https://github.com/kubernetes/kubernetes/pull/144552>  
  <https://github.com/kubernetes/kubernetes/pull/142410#issuecomment-7331056850>  
  > Bumping a large complex library like grpc in release branches risks
  > regressions [...] and introduction of other yet-unfound vulnerabilities.

  This is upstream's pending cherry pick of the gRPC bump onto `release-1.37`,
  as of commit `563f1a8ca8cc`, without its changes to `vendor/`. Re-vendoring
  reproduces those: The resulting `vendor/` directory is identical to the one of
  the pull request. Besides gRPC, it moves the OpenTelemetry core modules to
  v1.45.0, and a few modules those require. It fixes [CVE-2026-84304],
  [CVE-2026-84445] and [CVE-2026-84303].

  None of the gRPC findings are reachable in `kube-proxy`, as it neither opens
  nor accepts gRPC connections. gRPC gets linked in via API server and kubelet
  packages, of which `kube-proxy` only uses constants and HTTP debug handlers.
  `grpc.NewServer` is unreachable according to `deadcode`, and the gRPC clients
  for etcd, KMS, konnectivity, CRI and the OTLP trace exporter are created by
  code that `kube-proxy` cannot be configured to run. `govulncheck` reports
  [CVE-2026-84304] as reachable nonetheless, which is an artifact of its call
  graph.

  So this change is not strictly necessary. It's a compromise between carrying
  findings of high severity in every scan and choosing dependency versions
  single-handedly: This is upstream's own change, and it passes upstream's CI.
  Upstream has it on hold because of the risk of regressions in the components
  that do use gRPC, which doesn't apply to `kube-proxy`.
* `golang.org/x/net` v0.62.0 → v0.64.0, via `files/go-mod-deps.patch`  
  This is the one flagged dependency that `kube-proxy` actually uses, namely for
  its HTTP/2 connections to the API server. v0.64.0 fixes [CVE-2026-97044] and
  [CVE-2026-97047], which have been published along with Go 1.27.5. Those aren't
  known to `govulncheck` yet, so there's no reachability verdict for them, and
  nothing upstream covers that version yet. It requires `golang.org/x/crypto`
  v0.60.0, which happens to clear [GO-2026-5932], the deprecation of the OpenPGP
  package that `kube-proxy` doesn't use.

## Go toolchain

Upstream builds Kubernetes 1.37 with [Go 1.26]. This image is built with Go
1.27, like k0s 1.37 is, but with `GOEXPERIMENT=nojsonv2`. As of Go 1.27,
`encoding/json` is [backed by the new `encoding/json/v2` implementation]. Opting
out keeps the JSON implementation that upstream tests with.

## False positive security vulnerabilities

The following security advisories do not affect this image:

* [CVE-2026-128085] in `go.opentelemetry.io/otel/sdk` and
  `go.opentelemetry.io/otel/trace`  
  <https://github.com/kubernetes/kubernetes/pull/144762>  
  This is about the length limit of span attributes. `kube-proxy` never sets up
  a tracer provider: `tracing.NewProvider` is unreachable according to
  `deadcode`, so all spans are no-ops. `govulncheck` reports it as reachable
  nonetheless, same as [CVE-2026-128086], which trivy doesn't flag. Upstream has
  a cherry pick of v1.47.0 pending that fixes both. It conflicts with the gRPC
  one, which is why it isn't applied here.
* [CVE-2026-81870] in `go.opentelemetry.io/otel/exporters/otlp/otlptrace`
  and its `otlptracegrpc` module  
  This is about the exporter's configuration ending up in logs. `kube-proxy`
  never creates an exporter, see above. Upstream's pull requests leave the
  exporters at v1.44.0.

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
[security processes]: https://github.com/kubernetes/community/blob/main/contributors/guide/security.md#what-we-do-not-treat-as-a-vulnerability
[Go 1.26]: https://github.com/kubernetes/kubernetes/blob/v1.37.4/.go-version
[backed by the new `encoding/json/v2` implementation]: https://go.dev/doc/go1.27#jsonv2
[CVE-2026-81870]: https://avd.aquasec.com/nvd/cve-2026-81870
[CVE-2026-84303]: https://avd.aquasec.com/nvd/cve-2026-84303
[CVE-2026-84304]: https://avd.aquasec.com/nvd/cve-2026-84304
[CVE-2026-84445]: https://avd.aquasec.com/nvd/cve-2026-84445
[CVE-2026-97044]: https://go.dev/issue/82374
[CVE-2026-97047]: https://go.dev/issue/82948
[CVE-2026-128085]: https://avd.aquasec.com/nvd/cve-2026-128085
[CVE-2026-128086]: https://pkg.go.dev/vuln/GO-2026-6975
[GO-2026-5932]: https://pkg.go.dev/vuln/GO-2026-5932
