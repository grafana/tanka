# kubectl, helm, kustomize and jb are built from their release tags rather than
# downloaded, because the upstream binaries lag behind on Go and golang.org/x
# security fixes. The module versions below override the ones upstream pins, which
# is also why vendor directories are removed before building.
# renovate: datasource=go depName=golang.org/x/crypto
ARG X_CRYPTO_VERSION=v0.60.0
# renovate: datasource=go depName=golang.org/x/net
ARG X_NET_VERSION=v0.64.0
# renovate: datasource=go depName=golang.org/x/sys
ARG X_SYS_VERSION=v0.50.0
# renovate: datasource=go depName=golang.org/x/text
ARG X_TEXT_VERSION=v0.44.0
# renovate: datasource=go depName=go.opentelemetry.io/otel
ARG OTEL_VERSION=v1.47.0

# build kubectl
FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS kubectl
WORKDIR /tmp/kubernetes
ARG KUBECTL_VERSION=1.35.12
ARG X_NET_VERSION
ARG X_TEXT_VERSION
ARG OTEL_VERSION
RUN apk add --no-cache 'ca-certificates>=20261020-r0' git && \
    update-ca-certificates
RUN git clone --depth 1 --branch "v${KUBECTL_VERSION}" https://github.com/kubernetes/kubernetes . && \
    rm -rf vendor && \
    export CGO_ENABLED=0 GOWORK=off GOFLAGS=-mod=mod && \
    go get "golang.org/x/net@${X_NET_VERSION}" \
        "golang.org/x/text@${X_TEXT_VERSION}" \
        "go.opentelemetry.io/otel@${OTEL_VERSION}" \
        "go.opentelemetry.io/otel/trace@${OTEL_VERSION}" && \
    ldflags="-s -w" && \
    for pkg in k8s.io/client-go/pkg/version k8s.io/component-base/version; do \
        ldflags="${ldflags} -X ${pkg}.gitVersion=v${KUBECTL_VERSION}" && \
        ldflags="${ldflags} -X ${pkg}.gitMajor=$(echo "${KUBECTL_VERSION}" | cut -d. -f1)" && \
        ldflags="${ldflags} -X ${pkg}.gitMinor=$(echo "${KUBECTL_VERSION}" | cut -d. -f2)" && \
        ldflags="${ldflags} -X ${pkg}.gitCommit=$(git rev-parse HEAD)" && \
        ldflags="${ldflags} -X ${pkg}.gitTreeState=clean" && \
        ldflags="${ldflags} -X ${pkg}.buildDate=$(TZ=UTC git log -1 --date=format-local:%Y-%m-%dT%H:%M:%SZ --format=%cd)" || exit 1; \
    done && \
    go build -trimpath -tags selinux,notest,grpcnotrace -ldflags "${ldflags}" -o /usr/local/bin/kubectl ./cmd/kubectl

# build jsonnet-bundler
FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS jb
WORKDIR /tmp/jsonnet-bundler
# renovate: datasource=github-releases depName=jsonnet-bundler/jsonnet-bundler
ARG JB_VERSION=v0.6.1
ARG X_SYS_VERSION
RUN apk add --no-cache 'ca-certificates>=20261020-r0' git make bash && \
    update-ca-certificates
RUN git clone --depth 1 --branch "${JB_VERSION}" https://github.com/jsonnet-bundler/jsonnet-bundler . && \
    rm -rf vendor && \
    go get "golang.org/x/sys@${X_SYS_VERSION}" && \
    make static VERSION="${JB_VERSION}" && \
    mv _output/jb /usr/local/bin/jb

# build helm
FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS helm
WORKDIR /tmp/helm
ARG HELM_VERSION=3.22.2
ARG X_CRYPTO_VERSION
ARG X_NET_VERSION
RUN apk add --no-cache 'ca-certificates>=20261020-r0' git make bash && \
    update-ca-certificates
RUN git clone --depth 1 --branch "v${HELM_VERSION}" https://github.com/helm/helm . && \
    go get "golang.org/x/net@${X_NET_VERSION}" "golang.org/x/crypto@${X_CRYPTO_VERSION}" && \
    make build VERSION="v${HELM_VERSION}" GIT_DIRTY=clean && \
    mv bin/helm /usr/local/bin/helm

# build kustomize
FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS kustomize
WORKDIR /tmp/kustomize
ARG KUSTOMIZE_VERSION=5.8.3
RUN apk add --no-cache 'ca-certificates>=20261020-r0' git && \
    update-ca-certificates
RUN git clone --depth 1 --branch "kustomize/v${KUSTOMIZE_VERSION}" https://github.com/kubernetes-sigs/kustomize . && \
    cd kustomize && \
    CGO_ENABLED=0 GOWORK=off go build -trimpath \
        -ldflags "-s -w -X sigs.k8s.io/kustomize/api/provenance.version=v${KUSTOMIZE_VERSION} -X sigs.k8s.io/kustomize/api/provenance.buildDate=$(TZ=UTC git log -1 --date=format-local:%Y-%m-%dT%H:%M:%SZ --format=%cd)" \
        -o /usr/local/bin/kustomize .

FROM golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS build
WORKDIR /app
COPY . .
RUN make static

# assemble final container
FROM alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
RUN apk add --no-cache 'ca-certificates>=20261020-r0' coreutils diffutils less git openssh-client && \
    update-ca-certificates && \
    apk upgrade --quiet
COPY --from=build /app/tk /usr/local/bin/tk
COPY --from=kubectl /usr/local/bin/kubectl /usr/local/bin/kubectl
COPY --from=jb /usr/local/bin/jb /usr/local/bin/jb
COPY --from=helm /usr/local/bin/helm /usr/local/bin/helm
COPY --from=kustomize /usr/local/bin/kustomize /usr/local/bin/kustomize
WORKDIR /app
ENTRYPOINT ["/usr/local/bin/tk"]
