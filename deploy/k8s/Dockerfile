FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps ./apps
COPY common ./common
COPY domain ./domain
COPY internal ./internal
ARG TARGETOS
ARG TARGETARCH
RUN set -eu; for app in admin client sys job scheduler; do \
      CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" go build -trimpath -o "/out/$app" "./apps/$app"; \
    done

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai
COPY --from=build /out/ /app/
USER 10001:10001
