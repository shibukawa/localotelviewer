ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS otelviewer

FROM node:24-bookworm-slim AS build
WORKDIR /src
COPY package.json app.js app.test.js ./
RUN npm test

FROM node:24-bookworm-slim
ENV XDG_CACHE_HOME=/tmp/.cache
WORKDIR /app
COPY --from=otelviewer /localotelviewer ./otelviewer
COPY --from=build /src/package.json /src/app.js ./

EXPOSE 8080 19999
ENTRYPOINT ["./otelviewer", "process-node", "--listen", "0.0.0.0:19999", "--", "node"]
CMD ["app.js"]
