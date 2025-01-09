# Step 1: Frontend
FROM node:23-alpine AS frontend-build
WORKDIR /app
COPY ./ui/notebox-ui/package*.json ./
RUN npm install
COPY ./ui/notebox-ui/ ./
RUN npm run build

# Step 2: Backend + Build binary
FROM golang:1.21 AS backend-build
ARG GOOS
ARG GOARCH
ARG OUTPUT
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-build /app/dist ./internal/http/dist
RUN GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build \
	-ldflags="-s -w -X notebox/wiki/internal/http.EmbedFrontend=true -X notebox/wiki/internal/http.EnableCors=false -X notebox/wiki/internal/http.Environment=production" \
	-o /out/$(OUTPUT) ./cmd/notebox/main.go

# Step 3: Final image (small)
FROM alpine:3.20 AS final
WORKDIR /app
COPY --from=backend-build /out/notebox /app/notebox

EXPOSE 8080

USER nobody:nobody /app/notebox

ENTRYPOINT ["/app/notebox"]
