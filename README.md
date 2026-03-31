# Go Service Template

Production-ready microservice template with gRPC, OpenTelemetry, and health checks.

## Usage

```bash
# Create a new service
git clone https://github.com/DrDoof/go-service-template myservice
cd myservice
go mod edit -module github.com/yourorg/myservice
```

## Included

- gRPC server with interceptors (logging, recovery, tracing, metrics)
- OpenTelemetry integration
- Health checks (gRPC health protocol)
- Graceful shutdown
- Config from env + Vault
- Docker + Kubernetes manifests

## License

MIT
