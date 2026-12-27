FROM golang:1.27.5 AS build
WORKDIR /src
COPY services/go.mod services/go.sum ./
RUN go mod download
COPY services/ .
ARG SERVICE=api
RUN CGO_ENABLED=0 go build -o /out/service ./$SERVICE
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/service /service
COPY database/migrations /database/migrations
WORKDIR /
ENTRYPOINT ["/service"]
