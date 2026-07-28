ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM eclipse-temurin:21-jdk AS build
WORKDIR /src
COPY src ./src
RUN mkdir -p build/classes \
    && javac --release 21 --add-modules jdk.httpserver \
         -d build/classes src/SampleApp.java \
    && jar --create --file build/java-auto-sample.jar \
         --main-class SampleApp -C build/classes .

FROM eclipse-temurin:21-jre
ENV XDG_CACHE_HOME=/tmp/.cache
WORKDIR /app
COPY --from=localotelviewer /localotelviewer ./localotelviewer
COPY --from=build /src/build/java-auto-sample.jar ./

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process-java", "--listen", "0.0.0.0:19999", "--", "java", "--add-modules", "jdk.httpserver", "-jar"]
CMD ["java-auto-sample.jar"]
