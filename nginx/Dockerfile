# Stage 1: build the Angular frontend (production configuration)
FROM node:26-alpine AS frontend-build

# corepack is no longer bundled with node >= 25
RUN npm install -g pnpm@12.21.0

WORKDIR /app

COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./

RUN pnpm install --frozen-lockfile

COPY frontend/ ./

RUN pnpm exec ng build --configuration production

# Stage 2: build the Astro website (type check included)
FROM node:26-alpine AS web-build

RUN npm install -g pnpm@12.21.0

WORKDIR /app

COPY web/package.json web/pnpm-lock.yaml ./

RUN pnpm install --frozen-lockfile

COPY web/ ./

RUN pnpm build

# Stage 3: nginx serving the static website & frontend and proxying the api
FROM nginx:1.31-alpine

COPY --from=frontend-build /app/dist/motiva-erp-front/browser /usr/share/nginx/html
COPY --from=web-build /app/dist /usr/share/nginx/web

# Real client IP behind Cloudflare (included in the http context)
COPY nginx/cloudflare-realip.conf /etc/nginx/conf.d/00-cloudflare-realip.conf

# Shared location blocks (not templates: no env substitution)
COPY nginx/snippets/ /etc/nginx/snippets/

# Rendered with envsubst at container start (only ${API_HOST} and ${API_PORT} are substituted)
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template

ENV NGINX_ENVSUBST_FILTER=API_
