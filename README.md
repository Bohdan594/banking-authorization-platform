# Banking Authorization Platform

A Go project for testing access to bank accounts and transfers with synthetic data.

## 🔐 Authorization

- **Keycloak** handles sign-in and issues tokens.
- **OpenFGA** checks who owns or can view an account.
- **OPA** applies Rego rules and updates policy bundles from an OCI registry.

## ⚙️ Infrastructure

- **gRPC, PostgreSQL, and Redis** provide user group data to OPA.
- **Kubernetes and Docker Compose** run the services locally.
- **Prometheus and Grafana** track traffic, latency, errors, and cache activity.