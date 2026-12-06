# Сборка статики во временном образе: в финальный попадает только dist,
# поэтому в проде нет ни node_modules, ни исходников, ни dev-зависимостей.
FROM node:22-alpine AS build

WORKDIR /app

# Сначала только манифесты — слой с зависимостями кешируется,
# пока не менялся package-lock.json.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM caddy:2-alpine

COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist /srv

EXPOSE 80 443
