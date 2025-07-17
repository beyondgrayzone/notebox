# Step 1: Frontend
FROM node:26-alpine AS frontend-build
WORKDIR /app
ARG APP_VERSION
COPY ./ui/notebox-ui/package*.json ./
RUN npm install
COPY ./ui/notebox-ui/ ./
RUN VITE_API_URL=/ APP_VERSION=${APP_VERSION} npm run build

# Step 2: Backend + Build binary
FROM golang:1.26-alpine AS backend-build
WORKDIR /app
ARG DISABLE_REFRESH_TOKEN_RATE_LIMIT=false
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-build /app/dist ./internal/http/dist
RUN CGO_ENABLED=0 go build \
	-ldflags="-s -w -X notebox/wiki/internal/http.EmbedFrontend=true -X notebox/wiki/internal/http.Environment=production -X notebox/wiki/internal/wiki/auth.DisableRefreshTokenRateLimit=${DISABLE_REFRESH_TOKEN_RATE_LIMIT}" \
	-o /out/notebox ./cmd/notebox/main.go

# Step 3: Final image (small)
FROM alpine:3.23 AS final
WORKDIR /app
COPY --from=backend-build /out/notebox /app/notebox

COPY ./docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 8080

RUN mkdir -p /app/data && chmod 777 /app/data

LABEL org.opencontainers.image.title="NoteBox" \
      org.opencontainers.image.description="NoteBox – A fast wiki for people who think in folders, not feeds" \
      org.opencontainers.image.url="https://demo.notebox.com" \
      org.opencontainers.image.source="https://github.com/beyondgrayzone/notebox" \
      org.opencontainers.image.licenses="MIT"

ENTRYPOINT ["/docker-entrypoint.sh"]
