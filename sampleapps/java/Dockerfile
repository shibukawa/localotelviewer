ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM eclipse-temurin:21-jdk AS build
WORKDIR /src
COPY gradle ./gradle
COPY gradlew build.gradle settings.gradle ./
RUN chmod +x gradlew \
    && ./gradlew --no-daemon dependencies
COPY src ./src
RUN ./gradlew --no-daemon installDist

FROM eclipse-temurin:21-jre
WORKDIR /app
COPY --from=localotelviewer /localotelviewer ./localotelviewer
COPY --from=build /src/build/install/micronaut-otel-sample ./application

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process", "--listen", "0.0.0.0:19999", "--"]
CMD ["./application/bin/micronaut-otel-sample"]
