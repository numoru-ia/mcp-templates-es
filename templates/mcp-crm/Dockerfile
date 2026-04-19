FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/mcp-crm ./templates/mcp-crm/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mcp-crm /usr/local/bin/mcp-crm
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/mcp-crm"]
CMD ["--transport=http", "--port=8080"]
