# From docs/selection/studies/front-end/react-vite/app/: docker build -t spike-web-react-vite .
FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# Static files only: no Node.js at run time.
FROM nginxinc/nginx-unprivileged:alpine
ENV PORT=3000
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 3000
