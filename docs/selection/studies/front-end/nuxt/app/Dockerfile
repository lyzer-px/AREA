# From docs/selection/studies/front-end/nuxt/app/: docker build -t spike-web-nuxt .
FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm install --ignore-scripts
COPY . .
RUN npx nuxt prepare && npm run build

# .output holds the server and its own node_modules: nothing else is needed.
FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=3000 HOST=0.0.0.0
COPY --from=build /app/.output ./.output
USER node
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]
