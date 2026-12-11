# syntax=docker/dockerfile:1

# ---- building ----
FROM node:lts-alpine AS build
WORKDIR /app

# First dependencies from package.json
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# API address
ARG VITE_API_URL=""
ENV VITE_API_URL=$VITE_API_URL
RUN npm run build

# ---- running ----
FROM nginx:stable-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80