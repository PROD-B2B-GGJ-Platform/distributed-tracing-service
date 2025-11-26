# Distributed Tracing Service

Distributed tracing service using Jaeger and OpenTracing for the B2B Platform.

## Version
10.0.0.1

## Technology Stack
- Go 1.21
- Jaeger
- OpenTracing
- Kubernetes

## Features

### Implemented (MVP)
- ✅ Trace retrieval API
- ✅ Trace search functionality
- ✅ Service discovery
- ✅ Dependency graph generation
- ✅ HTTP instrumentation

### Not Implemented
- ❌ Jaeger client integration (using mocks)
- ❌ Auto-instrumentation for all services
- ❌ Database query instrumentation
- ❌ Kafka producer/consumer instrumentation
- ❌ Performance bottleneck detection
- ❌ Trace sampling strategies

## API Endpoints

### Get Trace
```http
GET /api/v1/traces/{traceId}
```

### Search Traces
```http
GET /api/v1/traces/search?service=api-gateway&operation=GET /users
```

### Get Services
```http
GET /api/v1/services
```

### Get Dependencies
```http
GET /api/v1/services/dependencies
```

## Port
8101

## License
Proprietary - GoGrabJob B2B Platform

