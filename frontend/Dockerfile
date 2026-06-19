FROM node:20-alpine AS builder

RUN npm install -g pnpm

WORKDIR /app

# context is repo root so both frontend/ and Caddyfile are accessible
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY frontend/ .

ARG VITE_TG_BOT_NAME=AromaTypeBot
ENV VITE_TG_BOT_NAME=$VITE_TG_BOT_NAME

RUN pnpm build

# ---- runtime ----
FROM caddy:2-alpine

COPY --from=builder /app/dist /srv
COPY Caddyfile /etc/caddy/Caddyfile
