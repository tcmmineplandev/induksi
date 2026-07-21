FROM node:26-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
ENV PUBLIC_API_URL="http://172.26.200.91:7500/api"
RUN npm run build

FROM node:26-alpine
WORKDIR /app
COPY --from=builder /app/package*.json ./
COPY --from=builder /app/build ./build
COPY --from=builder /app/node_modules ./node_modules

EXPOSE 7300
ENV PORT=7300
CMD ["node", "build/index.js"]
