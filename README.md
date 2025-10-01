# Mock Server

Simple HTTP mock server configured via YAML.

## Usage

```bash
# Run with default config (config.yaml) on port 8080
go run main.go

# Specify config file and port
go run main.go -config myconfig.yaml -port 9000

# Build and run
go build -o mockserver
./mockserver
```

## Config Format

```yaml
routes:
  - path: /foo/bar/baz
    code: 503                # HTTP status code (default: 200)
    response: "Not Available"
    content_type: json       # json, xml, text, html, or full MIME type
```

## Examples

```bash
# Test the endpoints
curl http://localhost:8080/foo/bar/baz
curl http://localhost:8080/api/widgets
curl http://localhost:8080/health
```
