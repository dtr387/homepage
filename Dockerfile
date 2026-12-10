# Multi-stage build: compile a static Go binary, then ship it in a minimal
# distroless image. Templates, static files, and content are embedded in the
# binary (see go:embed in main.go), so the final image needs nothing else.

FROM golang:1.27 AS build
WORKDIR /src
# No third-party dependencies, so go.mod alone defines the module.
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /bin/homepage .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /bin/homepage /homepage
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/homepage"]
