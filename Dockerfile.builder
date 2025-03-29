# Stage 1: Frontend build
FROM node:25-alpine AS frontend

WORKDIR /ui

COPY ./ui/notebox-ui/package.json ./package.json
COPY ./ui/notebox-ui/package-lock.json ./package-lock.json
RUN npm install

COPY ./ui/notebox-ui/ ./
RUN VITE_API_URL=/ npm run build

# Stage 2: Go backend build
FROM golang:1.25-alpine AS builder

ARG GOOS
ARG GOARCH
ARG CGO_ENABLED=0
ARG OUTPUT=notebox

ENV GOOS=${GOOS}
ENV GOARCH=${GOARCH}
ENV CGO_ENABLED=${CGO_ENABLED}

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Copy built frontend
COPY --from=frontend /ui/dist ./internal/http/dist

RUN go build \
  -ldflags="-s -w -X notebox/wiki/internal/http.EmbedFrontend=true -X notebox/wiki/internal/http.EnableCors=false -X notebox/wiki/internal/http.Environment=production" \
  -o /out/${OUTPUT} ./cmd/notebox/main.go
