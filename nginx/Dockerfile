FROM node:22.19.0-bookworm-slim AS build
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
ARG VITE_YANDEX_MAPS_API_KEY
ARG VITE_YANDEX_SUGGEST_API_KEY
RUN npm run build
RUN VITE_API_BASE_URL=/mirror npm run build -- --base=/mirror/ --outDir=dist/mirror

FROM alpine:3.23
RUN apk add --no-cache nginx nginx-mod-http-headers-more
COPY nginx/nginx.conf /etc/nginx/nginx.conf
COPY nginx/default.conf /etc/nginx/http.d/default.conf
COPY --from=build /app/dist/ /srv/joinup/
COPY static/ /srv/joinup/static/
COPY images/use-case.svg report/ui-search.png /srv/joinup/static/img/
COPY images/*.svg images/*.png images/bpmn.drawio /srv/joinup/images/
COPY README.md /tmp/README.md
RUN sed '/^## Лабораторная работа №2\./,$d' /tmp/README.md > /srv/joinup/Readme.md
CMD ["nginx", "-g", "daemon off;"]
