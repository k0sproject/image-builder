# kube-proxy

This is k0s's [kube-proxy] image. It's an Alpine variant of what can be found in
the upstream [iptables-distroless] image, plus the `kube-proxy` executable. It
uses the new binary `iptables-wrapper`, so that it doesn't need a shell anymore.

## Changes to upstream's dependencies

Kubernetes v1.36.8 vendors some Go modules in versions that are flagged by
security scanners. Upstream doesn't treat such findings as vulnerabilities
unless the affected code is reachable, see its [security processes], and is
reluctant to bump dependencies on release branches. This image follows suit: It
only changes dependencies where upstream has that very change pending, or where
`kube-proxy` actually uses the affected code. Whatever remains flagged is
explained [below](#false-positive-security-vulnerabilities). The Dockerfile
applies the patches from `files/` and re-vendors the workspace before building.

* `google.golang.org/grpc` v1.79.3 → v1.85.0, via `files/k8s-pr-144619.patch`  
  <https://github.com/kubernetes/kubernetes/pull/144619>  
  <https://github.com/kubernetes/kubernetes/pull/142410#issuecomment-7331056850>  
  > Bumping a large complex library like grpc in release branches risks
  > regressions [...] and introduction of other yet-unfound vulnerabilities.

  This is upstream's pending cherry pick of the gRPC bump onto `release-1.36`,
  as of commit `847728b705e7`, without its changes to `vendor/`. Re-vendoring
  reproduces those: The resulting `vendor/` directory is identical to the one of
  the pull request. Besides gRPC, it moves the OpenTelemetry core modules and
  SDK to v1.45.0, and a few modules those require. For gRPC, it fixes
  [GHSA-hrxh-6v49-42gf], [CVE-2026-84304], [CVE-2026-84445] and
  [CVE-2026-84303]. Along the way, it fixes [CVE-2026-39883] in the
  OpenTelemetry SDK.

  None of the gRPC findings are reachable in `kube-proxy`, as it neither opens
  nor accepts gRPC connections. gRPC gets linked in via API server and kubelet
  packages, of which `kube-proxy` only uses constants and HTTP debug handlers.
  `grpc.NewServer` is unreachable according to `deadcode`, and the gRPC clients
  for etcd, KMS, konnectivity, CRI and the OTLP trace exporter are created by
  code that `kube-proxy` cannot be configured to run. `govulncheck` reports
  [GHSA-hrxh-6v49-42gf] and [CVE-2026-84304] as reachable nonetheless, which is
  an artifact of its call graph.

  So this change is not strictly necessary. It's a compromise between carrying
  findings of high severity in every scan and choosing dependency versions
  single-handedly: This is upstream's own change, and it passes upstream's CI.
  Upstream has it on hold because of the risk of regressions in the components
  that do use gRPC, which doesn't apply to `kube-proxy`.
* `golang.org/x/net` v0.62.0 → v0.64.0, via `files/go-mod-deps.patch`  
  This is the one flagged dependency that `kube-proxy` actually uses, namely for
  its HTTP/2 connections to the API server. v0.64.0 fixes [CVE-2026-97044] and
  [CVE-2026-97047], which have been published along with Go 1.26.12. Those
  aren't known to `govulncheck` yet, so there's no reachability verdict for
  them, and nothing upstream covers that version yet. It requires
  `golang.org/x/crypto` v0.60.0, which happens to clear [GO-2026-5932], the
  deprecation of the OpenPGP package that `kube-proxy` doesn't use.

## False positive security vulnerabilities

The following security advisories do not affect this image:

* [CVE-2026-128085] in `go.opentelemetry.io/otel/sdk` and
  `go.opentelemetry.io/otel/trace`  
  <https://github.com/kubernetes/kubernetes/pull/144763>  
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
  exporters at v1.40.0.
* [GHSA-gcjh-h69q-9w9g] in `github.com/google/cel-go`  
  <https://github.com/kubernetes/kubernetes/pull/141750>  
  `govulncheck` finds the affected functions not to be called. Upstream only
  moved to fixed versions on master, there's nothing pending for `release-1.36`.
* [CVE-2026-97050] in the Go standard library  
  <https://go.dev/issue/83251>  
  The flaw is in the new JSON implementation that backs `encoding/json` as of Go
  1.27. This image is built with Go 1.26, like upstream Kubernetes 1.36 and k0s
  1.36 are. Go 1.26 only compiles that implementation in when building with
  `GOEXPERIMENT=jsonv2`, which is neither the case for `kube-proxy` nor for
  `iptables-wrapper`. That's why the fix has been [backported to Go 1.27 only].
  The Go vulnerability database accounts for that: [GO-2026-7038] lists
  `encoding/json` as affected from Go 1.27.0 on, and only `encoding/json/v2`
  from Go 1.25.0 on.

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
[backported to Go 1.27 only]: https://go.dev/issue/83817
[CVE-2026-39883]: https://avd.aquasec.com/nvd/cve-2026-39883
[CVE-2026-81870]: https://avd.aquasec.com/nvd/cve-2026-81870
[CVE-2026-84303]: https://avd.aquasec.com/nvd/cve-2026-84303
[CVE-2026-84304]: https://avd.aquasec.com/nvd/cve-2026-84304
[CVE-2026-84445]: https://avd.aquasec.com/nvd/cve-2026-84445
[CVE-2026-97044]: https://go.dev/issue/82374
[CVE-2026-97047]: https://go.dev/issue/82948
[CVE-2026-97050]: https://groups.google.com/g/golang-announce/c/m-SiZ8ZdQyI
[CVE-2026-128085]: https://avd.aquasec.com/nvd/cve-2026-128085
[CVE-2026-128086]: https://pkg.go.dev/vuln/GO-2026-6975
[GHSA-gcjh-h69q-9w9g]: https://github.com/advisories/GHSA-gcjh-h69q-9w9g
[GHSA-hrxh-6v49-42gf]: https://github.com/advisories/GHSA-hrxh-6v49-42gf
[GO-2026-5932]: https://pkg.go.dev/vuln/GO-2026-5932
[GO-2026-7038]: https://github.com/golang/vulndb/blob/master/data/reports/GO-2026-7038.yaml
