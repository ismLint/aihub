FROM golang:1.23.4-alpine3.20 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/aihub-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/aihub-api /aihub-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/aihub-api"]
