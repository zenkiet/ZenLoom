FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/breakdown ./cmd/breakdown

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/breakdown /breakdown
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/breakdown"]
