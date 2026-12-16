# Build the CloudPilot CLI into a small image:
#   docker build -t cloudpilot .
#   docker run --rm -e CLOUDPILOT_TOKEN=... cloudpilot instance list
FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/cloudpilot ./cmd/cloudpilot \
 && CGO_ENABLED=0 go build -o /out/mockserver ./cmd/mockserver

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/cloudpilot /out/mockserver /usr/local/bin/
ENTRYPOINT ["/usr/local/bin/cloudpilot"]
