FROM node:22-bookworm-slim@sha256:c3de60bf2f9dd0ac6370e6117950ff62d6e339527e7472301c9c78a017978392 AS node

FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS build
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/npm
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm
WORKDIR /src
COPY . .
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN bash web/build-production.sh
RUN apt-get update && apt-get install -y --no-install-recommends curl jq unzip && bash tools/release/controller/build-artifacts.sh /client --client-only

FROM debian:bookworm-slim@sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /src/web/xpanel-controller /usr/local/bin/xpanel-controller
COPY --from=build /client/usr/local/lib/xui/ /usr/local/lib/xui/
COPY --from=build /src/web/src/LICENSE.3x-ui /src/tools/release/controller/LICENSE.Xray-core /src/tools/release/controller/LICENSE.sing-box /src/tools/release/controller/THIRD_PARTY.md /src/internal/contracts/coreversions/versions.json /usr/share/doc/xui-controller/
WORKDIR /var/lib/xui
EXPOSE 80 443
ENTRYPOINT ["/usr/local/bin/xpanel-controller"]
