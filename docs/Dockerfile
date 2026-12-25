FROM node:24-alpine AS build
WORKDIR /docs
RUN npm install -g --ignore-scripts --no-audit --no-fund sourcey@3.9.6 @redocly/cli@2.99.0
RUN ln -s /usr/local/lib/node_modules node_modules
COPY api/server /api/server
RUN redocly bundle /api/server/openapi.yaml --overlay=/api/server/common/overlay.yaml -o openapi.yaml
COPY docs .
RUN sourcey build

FROM scratch AS site
COPY --from=build /docs/dist /

FROM busybox:1.37
COPY --from=site / /www/service-tracker/
CMD ["httpd", "-f", "-p", "8000", "-h", "/www"]
