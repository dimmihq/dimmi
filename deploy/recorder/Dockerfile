# The machine that films products and makes videos of them: a browser on a
# screen of its own, ffmpeg, and dimmi-recorder in front of them. Built from
# the top of the repository:
#
#   docker build -f deploy/recorder/Dockerfile -t dimmi-recorder .
#   docker run -p 8090:8090 -e DIMMI_RECORDER_TOKEN=... --shm-size 2g dimmi-recorder
#
# It wants 4 vCPUs and 8 GB of memory: fewer drop pictures while it films.
# The Noto fonts cover every language a video can be narrated in.

FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS build
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY app app
COPY cmd/dimmi-recorder cmd/dimmi-recorder
COPY framework framework
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /dimmi-recorder ./cmd/dimmi-recorder

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates chromium ffmpeg fonts-inter fonts-noto-cjk fonts-noto-color-emoji fonts-noto-core tini xvfb \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home recorder
COPY --from=build /dimmi-recorder /usr/local/bin/dimmi-recorder
USER recorder
EXPOSE 8090
ENTRYPOINT ["tini", "--", "dimmi-recorder"]
