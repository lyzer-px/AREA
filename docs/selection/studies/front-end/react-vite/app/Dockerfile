# Build from docs/selection/studies/front-end/ (the context needs mock-api/openapi.json):
#   docker build -f react-vite/app/Dockerfile -t spike-web-react-vite .
FROM node:22-alpine AS build
WORKDIR /src/react-vite/app
COPY mock-api/openapi.json /src/mock-api/openapi.json
COPY react-vite/app/package*.json ./
RUN npm install
COPY react-vite/app/ ./
RUN npm run build

# Static files only: no Node.js at run time.
FROM nginxinc/nginx-unprivileged:alpine
ENV PORT=3000 AREA_API_URL=http://mock-api:8080
COPY react-vite/app/nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /src/react-vite/app/dist /usr/share/nginx/html
EXPOSE 3000
