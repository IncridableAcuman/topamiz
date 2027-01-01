# Production image for Render (render.yaml): the API also serves the built
# web app, so the site, API and WebSocket share one origin.
# Local development keeps using backend/Dockerfile and docker-compose.yml.

FROM node:24-slim AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
# Empty API URL = same origin (relative /api/... and wss://<host>/api/v1/realtime).
ENV VITE_API_URL=""
RUN npm run build

FROM golang:1.26.12-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/topamizctl ./cmd/topamizctl

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/api /api
COPY --from=api /out/topamizctl /topamizctl
COPY --from=web /web/dist /app/public
ENV PUBLIC_DIR=/app/public HTTP_ADDR=:8080
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
