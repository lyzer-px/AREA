# Build from docs/selection/studies/front-end/ (the context needs mock-api/openapi.json):
#   docker build -f nuxt/app/Dockerfile -t spike-web-nuxt .
FROM node:22-alpine AS build
WORKDIR /src/nuxt/app
COPY mock-api/openapi.json /src/mock-api/openapi.json
COPY nuxt/app/package*.json ./
RUN npm install --ignore-scripts
COPY nuxt/app/ ./
RUN npx nuxt prepare && npm run build

# .output holds the server and its own node_modules: nothing else is needed.
FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=3000 HOST=0.0.0.0
COPY --from=build /src/nuxt/app/.output ./.output
USER node
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]
