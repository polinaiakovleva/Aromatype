# Build context: repo root (docker compose sets context: .)
FROM node:20-alpine AS builder

# Vite заменяет VITE_* переменные на этапе сборки — передаём как build arg
ARG VITE_TG_BOT_NAME=AromaTypeBot
ENV VITE_TG_BOT_NAME=$VITE_TG_BOT_NAME

WORKDIR /app

COPY webfrontend/package.json webfrontend/package-lock.json* ./
RUN npm ci --prefer-offline 2>/dev/null || npm install

COPY webfrontend/ .
RUN npm run build

# ---- runtime ----
FROM caddy:2-alpine

COPY --from=builder /app/dist /srv
COPY webfrontend/Caddyfile /etc/caddy/Caddyfile
