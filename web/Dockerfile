# syntax=docker/dockerfile:1

FROM node:22-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# Переменные с префиксом PUBLIC_ попадают в клиентский код на сборке,
# поэтому адрес API задаётся здесь, а не в рантайме.
ARG PUBLIC_API_ORIGIN=""
ARG PUBLIC_TELEGRAM_BOT=""
ARG PUBLIC_DEV_LOGIN=""
ENV PUBLIC_API_ORIGIN=$PUBLIC_API_ORIGIN \
    PUBLIC_TELEGRAM_BOT=$PUBLIC_TELEGRAM_BOT \
    PUBLIC_DEV_LOGIN=$PUBLIC_DEV_LOGIN
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production

COPY package.json package-lock.json ./
RUN npm ci --omit=dev && npm cache clean --force
COPY --from=build /app/dist ./dist

USER node
EXPOSE 4321
CMD ["node", "./dist/server/entry.mjs"]
