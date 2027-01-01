# Advanced Usage & Examples

**portpulse** is designed to fit seamlessly into shell scripts, CI/CD health checks, and local development workflows.

## Common Scenarios

### 1. Check Local Database Readiness
Verify that PostgreSQL is accepting connections before running migrations:

    portpulse -host 127.0.0.1 -port 5432 -timeout 1000

### 2. Measure Cloud Endpoint Latency
Test TCP handshake speed to an external HTTPS service:

    portpulse -host github.com -port 443

### 3. Use in Shell Scripts (Exit Codes)
`portpulse` exits with status `0` when the port is open and `1` when closed or timed out:

    if portpulse -host 10.0.0.12 -port 6379 -timeout 500; then
        echo "Redis is online"
    else
        echo "Redis is unreachable"
    fi

### 4. Run via Docker

    docker build -t portpulse .
    docker run --rm portpulse -host example.com -port 80
