FROM golang:1.26-alpine AS build

ENV CGO_ENABLED=0 GOWORK=off
WORKDIR /src

COPY proto/go.mod proto/go.sum ./proto/
COPY backend/core-service/go.mod backend/core-service/go.sum ./backend/core-service/
RUN cd backend/core-service && go mod download

COPY proto ./proto
COPY backend/core-service ./backend/core-service
RUN cd backend/core-service && go build -trimpath -ldflags="-s -w" -o /out/core-service ./cmd/core-service

FROM alpine:3.22

RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/core-service /usr/local/bin/core-service
USER app

EXPOSE 50051
ENTRYPOINT ["core-service"]
CMD ["serve"]
