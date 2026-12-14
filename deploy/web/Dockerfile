# syntax=docker/dockerfile:1

# Build context: the repository root  (docker build -f deploy/web/Dockerfile .)
# One nginx image serving both SPAs, routed by host: the public site and the
# admin. The API is a separate container reached through API_UPSTREAM.

FROM node:22-alpine AS site-build
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci
COPY frontend/ .
RUN npm run build

FROM node:22-alpine AS admin-build
WORKDIR /app
COPY admin/package.json admin/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci
COPY admin/ .
RUN npm run build

FROM nginx:1.27-alpine AS runtime
# Rendered by the nginx image entrypoint (envsubst) into /etc/nginx/conf.d.
ENV API_UPSTREAM=http://api:8080 \
    DNS_RESOLVER=127.0.0.11 \
    SITE_HOST=_ \
    ADMIN_HOST=admin.invalid
COPY deploy/web/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=site-build /app/dist /usr/share/nginx/html/site
COPY --from=admin-build /app/dist /usr/share/nginx/html/admin
EXPOSE 80
