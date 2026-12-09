FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
WORKDIR /src
ARG TARGETOS
ARG TARGETARCH
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/tcb-server ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S tcb && adduser -S -G tcb -u 10001 tcb
COPY --from=build /out/tcb-server /usr/local/bin/tcb-server
USER 10001:10001
EXPOSE 8080
ENV TCB_ADDR=:8080
ENTRYPOINT ["/usr/local/bin/tcb-server"]
