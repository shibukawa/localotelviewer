ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sampleapp .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=localotelviewer /localotelviewer ./localotelviewer
COPY --from=build /out/sampleapp ./sampleapp

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process", "--listen", "0.0.0.0:19999", "--"]
CMD ["./sampleapp"]
