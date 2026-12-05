FROM alpine:3.24

ARG TARGETPLATFORM

RUN apk add --no-cache git \
    && git config --system --add safe.directory /repo

COPY ${TARGETPLATFORM}/veru /usr/local/bin/veru

WORKDIR /repo
ENTRYPOINT ["/usr/local/bin/veru"]
