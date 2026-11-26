FROM node:22.19.0-bookworm-slim AS build

WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
ARG VITE_YANDEX_MAPS_API_KEY
ARG VITE_YANDEX_SUGGEST_API_KEY
RUN npm run build -- --base=/legacy/

FROM nginx:1.30.8-alpine

COPY --from=build /app/dist/ /usr/share/nginx/html/
