FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/topamizctl ./cmd/topamizctl

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
# Operator CLI: docker compose exec api /topamizctl set-role -email … -role admin
COPY --from=build /out/topamizctl /topamizctl
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
