ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM node:24-bookworm-slim AS build
WORKDIR /src
COPY package.json app.js app.test.js ./
RUN npm test

FROM node:24-bookworm-slim
ENV XDG_CACHE_HOME=/tmp/.cache
WORKDIR /app
COPY --from=localotelviewer /localotelviewer ./localotelviewer
COPY --from=build /src/package.json /src/app.js ./

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process-node", "--listen", "0.0.0.0:19999", "--", "node"]
CMD ["app.js"]
