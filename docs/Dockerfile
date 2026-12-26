FROM node:24-alpine AS bundle
RUN npm install -g --ignore-scripts --no-audit --no-fund @redocly/cli@2.99.0
WORKDIR /api
COPY api/server .
RUN redocly bundle openapi.yaml --overlay=overlay.yaml -o /openapi.yaml

FROM scratch AS openapi
COPY --from=bundle /openapi.yaml /

FROM node:24-alpine AS build
WORKDIR /docs
RUN npm install -g --ignore-scripts --no-audit --no-fund sourcey@3.9.6
RUN ln -s /usr/local/lib/node_modules node_modules
COPY --from=openapi /openapi.yaml .
COPY docs .
RUN sourcey build

FROM scratch AS site
COPY --from=build /docs/dist /

FROM busybox:1.37
COPY --from=site / /www/service-tracker/
CMD ["httpd", "-f", "-p", "8000", "-h", "/www"]
