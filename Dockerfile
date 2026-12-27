FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /pricera ./cmd/pricera

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pricera /pricera
EXPOSE 8080 50051
USER nonroot:nonroot
ENTRYPOINT ["/pricera"]
