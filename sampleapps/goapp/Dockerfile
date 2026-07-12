FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /sampleapp .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /sampleapp /sampleapp
EXPOSE 8080
ENTRYPOINT ["/sampleapp"]
