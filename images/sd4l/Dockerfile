# supla-device for Linux (sd4l) from SUPLA/supla-device, with a few tools
# for the Cmd sources, for the sd4l add-on of SuplaOS. Built by
# .github/workflows/sd4l.yml.
FROM debian:trixie-slim AS build

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       ca-certificates git build-essential cmake \
       libssl-dev libyaml-cpp-dev libcurl4-openssl-dev \
    && rm -rf /var/lib/apt/lists/*

# The default build type, as in its own Dockerfile: -O2 with GCC 14 turns
# up warnings that its -Werror stops on.
ARG SUPLA_DEVICE_VERSION=26.9.2
RUN git clone --depth 1 --branch "v${SUPLA_DEVICE_VERSION}" \
       https://github.com/SUPLA/supla-device.git /src \
    && cmake -S /src/extras/examples/linux -B /build \
       -DSUPLA_LINUX_REQUIRE_CURL=ON \
    && cmake --build /build -j"$(nproc)" \
    && strip /build/supla-device-linux

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       ca-certificates libssl3t64 libyaml-cpp0.8 libcurl4t64 \
       bash curl jq iputils-ping mosquitto-clients procps gettext-base tini \
    && rm -rf /var/lib/apt/lists/*

COPY --from=build /build/supla-device-linux /usr/local/bin/
COPY sd4l-run.sh /usr/local/bin/
COPY example.yaml /usr/share/sd4l/

VOLUME /data
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/sd4l-run.sh"]
