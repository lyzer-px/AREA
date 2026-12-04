# Build from docs/selection/studies/front-end/ (the context needs mock-api/openapi.json):
#   docker build -f nextjs/app/Dockerfile -t spike-web-nextjs .
FROM node:22-alpine AS build
WORKDIR /src/nextjs/app
COPY mock-api/openapi.json /src/mock-api/openapi.json
COPY nextjs/app/package*.json ./
RUN npm install
COPY nextjs/app/ ./
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=3000 HOSTNAME=0.0.0.0
COPY --from=build /src/nextjs/app/.next/standalone ./
COPY --from=build /src/nextjs/app/.next/static ./.next/static
USER node
EXPOSE 3000
CMD ["node", "server.js"]
