# syntax=docker/dockerfile:1

# Build context: this directory.
FROM node:22-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY . .
RUN npm run build

FROM nginx:1.27-alpine AS runtime
# Rendered by the nginx image entrypoint (envsubst) into /etc/nginx/conf.d.
ENV API_UPSTREAM=http://api:8080 \
    DNS_RESOLVER=127.0.0.11
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
