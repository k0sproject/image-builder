# kube-proxy

This is k0s's [kube-proxy] image. It's an Alpine variant of what can be found in
the upstream [iptables-distroless] image, plus the `kube-proxy` executable. It
uses the new binary `iptables-wrapper`, so that it doesn't need a shell anymore.

## Changes to upstream's dependencies

Kubernetes v1.35.12 vendors some Go modules in versions that are flagged by
security scanners. Upstream doesn't treat such findings as vulnerabilities
unless the affected code is reachable, see its [security processes], and is
reluctant to bump dependencies on release branches. This image follows suit: It
only changes dependencies where upstream has that very change pending, or where
`kube-proxy` actually uses the affected code. Whatever remains flagged is
explained [below](#false-positive-security-vulnerabilities). The Dockerfile
applies the patches from `files/` and re-vendors the workspace before building.

* `google.golang.org/grpc` v1.72.2 → v1.85.0, via `files/k8s-pr-144620.patch`  
  <https://github.com/kubernetes/kubernetes/pull/144620>  
  <https://github.com/kubernetes/kubernetes/pull/142410#issuecomment-7331056850>  
  > Bumping a large complex library like grpc in release branches risks
  > regressions [...] and introduction of other yet-unfound vulnerabilities.

  This is upstream's pending cherry pick of the gRPC bump onto `release-1.35`,
  as of commit `c37543730348`, without its changes to `vendor/`. Re-vendoring
  reproduces those: The resulting `vendor/` directory is identical to the one of
  the pull request. Besides gRPC, it moves the OpenTelemetry core modules and
  SDK to v1.45.0, `golang.org/x/net` to v0.60.0, `golang.org/x/crypto` to
  v0.57.0, `golang.org/x/text` to v0.42.0 and the `go` directive to 1.26, and it
  fixes a few `go vet` findings in the kubelet that come with the latter. For
  gRPC, it fixes [CVE-2026-33186], [GHSA-hrxh-6v49-42gf], [CVE-2026-84304],
  [CVE-2026-84445] and [CVE-2026-84303]. Along the way, it fixes
  [CVE-2026-24051] and [CVE-2026-39883] in the OpenTelemetry SDK,
  [CVE-2026-39821], [CVE-2026-78659], [CVE-2026-78660], [CVE-2026-78663],
  [CVE-2026-78669] and [CVE-2026-97032] in `golang.org/x/net`, [CVE-2026-56854],
  [CVE-2026-56855] and [CVE-2026-78662] in `golang.org/x/crypto`, and
  [CVE-2026-56851] in `golang.org/x/text`.

  None of the gRPC findings are reachable in `kube-proxy`, as it neither opens
  nor accepts gRPC connections. gRPC gets linked in via API server and kubelet
  packages, of which `kube-proxy` only uses constants and HTTP debug handlers.
  `grpc.NewServer` is unreachable according to `deadcode`, and the gRPC clients
  for etcd, KMS, konnectivity, CRI and the OTLP trace exporter are created by
  code that `kube-proxy` cannot be configured to run. `govulncheck` reports
  [GHSA-hrxh-6v49-42gf] and [CVE-2026-84304] as reachable nonetheless, which is
  an artifact of its call graph.

  So this change is not strictly necessary. It's a compromise between carrying
  findings of critical and high severity in every scan and choosing dependency
  versions single-handedly: This is upstream's own change. In upstream's CI, the
  Go compatibility jobs fail on it, as they [need adjusting] to the new `go`
  directive, and so do two node e2e jobs for the kubelet's dynamic resource
  allocation. Neither concerns `kube-proxy`. Upstream has it on hold because of
  the risk of regressions in the components that do use gRPC, which doesn't
  apply to `kube-proxy`.
* `golang.org/x/net` v0.56.0 → v0.64.0, via `files/go-mod-deps.patch`  
  <https://github.com/kubernetes/kubernetes/pull/144653>  
  This is the one flagged dependency that `kube-proxy` actually uses, namely for
  its HTTP/2 connections to the API server. The gRPC cherry pick already moves
  it to v0.60.0, and upstream has another pull request open that moves
  `release-1.35` to v0.62.0. The latter fixes [CVE-2026-78661] and
  [CVE-2026-97045] in the HTML parser, which `kube-proxy` doesn't call. v0.64.0
  fixes [CVE-2026-97044] and [CVE-2026-97047], which have been published along
  with Go 1.26.12. Those aren't known to `govulncheck` yet, so there's no
  reachability verdict for them, and nothing upstream covers that version yet.
  It requires `golang.org/x/crypto` v0.60.0, which happens to clear
  [GO-2026-5932], the deprecation of the OpenPGP package that `kube-proxy`
  doesn't use. Drop the patch once `release-1.35` ships v0.64.0 or newer.

## False positive security vulnerabilities

The following security advisories do not affect this image:

* [CVE-2026-128085] in `go.opentelemetry.io/otel/sdk` and
  `go.opentelemetry.io/otel/trace`  
  <https://github.com/kubernetes/kubernetes/pull/144764>  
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
  exporters at v1.34.0.
* [GHSA-gcjh-h69q-9w9g] in `github.com/google/cel-go`  
  <https://github.com/kubernetes/kubernetes/pull/141750>  
  `govulncheck` finds the affected functions not to be called. Upstream only
  moved to fixed versions on master, there's nothing pending for `release-1.35`.
* [CVE-2026-97050] in the Go standard library  
  <https://go.dev/issue/83251>  
  The flaw is in the new JSON implementation that backs `encoding/json` as of Go
  1.27. This image is built with Go 1.26, like upstream Kubernetes 1.35 and k0s
  1.35 are. Go 1.26 only compiles that implementation in when building with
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
[need adjusting]: https://github.com/kubernetes/test-infra/pull/38387
[backported to Go 1.27 only]: https://go.dev/issue/83817
[CVE-2026-24051]: https://avd.aquasec.com/nvd/cve-2026-24051
[CVE-2026-33186]: https://avd.aquasec.com/nvd/cve-2026-33186
[CVE-2026-39821]: https://avd.aquasec.com/nvd/cve-2026-39821
[CVE-2026-39883]: https://avd.aquasec.com/nvd/cve-2026-39883
[CVE-2026-56851]: https://avd.aquasec.com/nvd/cve-2026-56851
[CVE-2026-56854]: https://avd.aquasec.com/nvd/cve-2026-56854
[CVE-2026-56855]: https://avd.aquasec.com/nvd/cve-2026-56855
[CVE-2026-78659]: https://avd.aquasec.com/nvd/cve-2026-78659
[CVE-2026-78660]: https://avd.aquasec.com/nvd/cve-2026-78660
[CVE-2026-78661]: https://avd.aquasec.com/nvd/cve-2026-78661
[CVE-2026-78662]: https://avd.aquasec.com/nvd/cve-2026-78662
[CVE-2026-78663]: https://avd.aquasec.com/nvd/cve-2026-78663
[CVE-2026-78669]: https://avd.aquasec.com/nvd/cve-2026-78669
[CVE-2026-81870]: https://avd.aquasec.com/nvd/cve-2026-81870
[CVE-2026-84303]: https://avd.aquasec.com/nvd/cve-2026-84303
[CVE-2026-84304]: https://avd.aquasec.com/nvd/cve-2026-84304
[CVE-2026-84445]: https://avd.aquasec.com/nvd/cve-2026-84445
[CVE-2026-97032]: https://avd.aquasec.com/nvd/cve-2026-97032
[CVE-2026-97044]: https://go.dev/issue/82374
[CVE-2026-97045]: https://avd.aquasec.com/nvd/cve-2026-97045
[CVE-2026-97047]: https://go.dev/issue/82948
[CVE-2026-97050]: https://groups.google.com/g/golang-announce/c/m-SiZ8ZdQyI
[CVE-2026-128085]: https://avd.aquasec.com/nvd/cve-2026-128085
[CVE-2026-128086]: https://pkg.go.dev/vuln/GO-2026-6975
[GHSA-gcjh-h69q-9w9g]: https://github.com/advisories/GHSA-gcjh-h69q-9w9g
[GHSA-hrxh-6v49-42gf]: https://github.com/advisories/GHSA-hrxh-6v49-42gf
[GO-2026-5932]: https://pkg.go.dev/vuln/GO-2026-5932
[GO-2026-7038]: https://github.com/golang/vulndb/blob/master/data/reports/GO-2026-7038.yaml
