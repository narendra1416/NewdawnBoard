# Stage 1 — build the app into static files
FROM node:24-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci --legacy-peer-deps
COPY . .
RUN npm run build

# Stage 2 — small image that only serves the build (no nginx)
FROM node:24-alpine
WORKDIR /app
RUN npm install -g npm@12.2.3 \
    && npm install -g vite@8.4.0 \
    && npm cache clean --force
USER node
COPY --from=build /app/dist ./dist
COPY vite.preview.config.js ./vite.config.js
EXPOSE 4173
CMD ["vite", "preview", "--host", "0.0.0.0", "--port", "4173"]
