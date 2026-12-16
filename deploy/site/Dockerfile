FROM node:22-alpine AS builder
WORKDIR /src

COPY apps/landing/package*.json ./apps/landing/
RUN cd apps/landing && npm install
COPY apps/landing ./apps/landing
RUN cd apps/landing && npm run build

COPY apps/docs/package*.json ./apps/docs/
RUN cd apps/docs && npm install
COPY apps/docs ./apps/docs
RUN cd apps/docs && npm run build

RUN mkdir -p /srv/site/docs \
 && cp -R apps/landing/dist/* /srv/site/ \
 && cp -R apps/docs/dist/* /srv/site/docs/

FROM caddy:2-alpine
COPY --from=builder /srv/site /srv/site
RUN printf ':80 {\n\troot * /srv/site\n\tencode zstd gzip\n\tredir /docs /docs/ permanent\n\thandle /docs/* {\n\t\ttry_files {path} /docs/index.html\n\t\tfile_server\n\t}\n\thandle {\n\t\ttry_files {path} /index.html\n\t\tfile_server\n\t}\n}\n' > /etc/caddy/Caddyfile
EXPOSE 80
