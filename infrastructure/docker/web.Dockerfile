FROM node:22-alpine AS build
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@12.31.0 --activate
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json ./apps/web/package.json
COPY packages/ ./packages/
RUN pnpm install --frozen-lockfile
COPY apps/web/ ./apps/web/
ARG API_URL=http://api:8080
ENV API_URL=$API_URL
WORKDIR /app/apps/web
RUN pnpm run build
FROM node:22-alpine
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@12.31.0 --activate
ENV NODE_ENV=production
COPY --from=build /app ./
WORKDIR /app/apps/web
EXPOSE 3000
CMD ["pnpm","run","start"]
