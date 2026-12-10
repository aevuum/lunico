FROM golang:1.26-alpine AS build

ENV CGO_ENABLED=0 GOWORK=off
WORKDIR /src

COPY proto/go.mod proto/go.sum ./proto/
COPY backend/api-gateway/go.mod backend/api-gateway/go.sum ./backend/api-gateway/
RUN cd backend/api-gateway && go mod download

COPY proto ./proto
COPY backend/api-gateway ./backend/api-gateway
RUN cd backend/api-gateway && go build -trimpath -ldflags="-s -w" -o /out/api-gateway ./cmd/api-gateway

FROM alpine:3.22

RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/api-gateway /usr/local/bin/api-gateway
USER app

EXPOSE 8080
ENTRYPOINT ["api-gateway"]
