# Stage 1: Development
FROM node:20-alpine AS development

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

EXPOSE 5173

CMD ["npm", "run", "dev", "--", "--host"]

# Stage 2: Builder for production
FROM development AS builder
RUN npm run build

# Stage 3: Production web server
FROM nginx:alpine AS production

COPY --from=builder /app/dist /usr/share/nginx/html

# Clean default nginx config and copy our custom one
RUN rm /etc/nginx/conf.d/default.conf
COPY nginx/default.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
