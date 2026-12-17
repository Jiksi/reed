FROM node:22-alpine AS builder
WORKDIR /src

RUN corepack enable
COPY apps/web/package.json apps/web/pnpm-lock.yaml apps/web/pnpm-workspace.yaml ./apps/web/
RUN cd apps/web && pnpm install --frozen-lockfile
COPY apps/web ./apps/web
RUN cd apps/web && pnpm run build

FROM node:22-alpine
WORKDIR /app
COPY --from=builder /src/apps/web/package.json ./package.json
COPY --from=builder /src/apps/web/server.mjs ./server.mjs
COPY --from=builder /src/apps/web/dist ./dist
COPY --from=builder /src/apps/web/node_modules ./node_modules

ENV HOST=0.0.0.0
ENV PORT=3000
EXPOSE 3000
CMD ["node", "server.mjs"]
