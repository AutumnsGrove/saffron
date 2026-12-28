# Two build stages and one small run stage: the box pulls the image and compiles nothing.

FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /src/web
# Node 25 and later no longer ship corepack, so pnpm is installed directly at a pinned version.
RUN npm install -g pnpm@10.32.1
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/build ./internal/webui/dist
# An empty data directory owned by nonroot, so a bare `docker run` can write.
RUN mkdir /out && mkdir /out/data
ARG TARGETOS=linux
ARG TARGETARCH=arm64
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
      -trimpath -buildvcs=false \
      -ldflags "-s -w -X github.com/AutumnsGrove/saffron/internal/version.Version=${VERSION}" \
      -o /out/saffron ./cmd/saffron

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="Saffron" \
      org.opencontainers.image.description="Your recipes, shopping list and meal plan in one place." \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/AutumnsGrove/saffron"
COPY --from=build /out/saffron /saffron
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV SAFFRON_DATA_DIR=/data SAFFRON_UPDATE_DIR=/update-signal
# Loopback only; `tailscale serve` on the host is the way in.
EXPOSE 8905
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s CMD ["/saffron", "healthcheck"]
ENTRYPOINT ["/saffron"]
CMD ["serve"]
