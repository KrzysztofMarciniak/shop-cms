# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go + AlpineJS + MongoDB full-stack web application called "shop-sklep" (Polish for "shop shop"). The project structure is organized around a dockerized microservices architecture with comprehensive monitoring.

## Architecture

The application follows a microservices pattern with:
- **Backend**: Go API service with MongoDB database, includes Prometheus metrics and structured logging
- **Frontend**: Vite + TailwindCSS + AlpineJS SPA with Handlebars templating
- **Infrastructure**: Docker Compose setup for both development and production environments
- **Monitoring**: Prometheus + Grafana + Loki stack for metrics and log aggregation

Key directories:
- `go-alpinejs-mongodb-stack/backend/src/` - Go API source code
- `go-alpinejs-mongodb-stack/frontend/src/` - Frontend assets and templates
- `go-alpinejs-mongodb-stack/monitoring/` - Monitoring configuration
- `makiety/` - UI mockups and design files

## Development Commands

### Quick Start
```bash
# Install frontend dependencies and start full dev stack
cd go-alpinejs-mongodb-stack/frontend && npm install && cd .. && ./develop.sh
```

### Frontend Development
```bash
cd go-alpinejs-mongodb-stack/frontend
npm install                    # Install dependencies
npm run dev                    # Start Vite dev server (port 5173)
npm run build                  # Build for production
npm run serve                  # Preview production build
```

### Backend Development
The Go backend runs in Docker containers. Main entry point: `backend/src/cmd/main.go`

### Infrastructure
```bash
# Development environment
./develop.sh                   # Start full dev stack with Docker Compose

# Production deployment
./prod.sh                      # Start production stack

# Clean up Docker resources
./docker-clean.sh              # Remove containers and images
```

### Monitoring
- Grafana dashboard: http://localhost:3000/
- Prometheus metrics: Configure datasource as `http://prometheus:9090`

## Code Architecture

### Backend Structure
- `internal/db/` - MongoDB connection and database utilities
- `internal/router/` - HTTP routing and middleware
- `internal/models/` - Data models (User, Session)
- `internal/middleware/` - Custom middleware (logging, metrics)
- `internal/prometheus/` - Metrics collection setup
- `internal/logs/` - Structured logging configuration
- `docs/` - Swagger API documentation

### Frontend Structure
- `src/partials/` - Handlebars template components
- `src/public/lang/` - Internationalization files (EN, DE, PL, JP, ZH, FR)
- `main.js` - AlpineJS application entry point
- `lang.js` - Internationalization logic

### Key Features
- User authentication with session management
- Multi-language support
- Prometheus metrics integration
- Structured logging with Loki
- NGINX reverse proxy with ModSecurity (production)
- Auto-generated API documentation with Swagger

## Docker Environment

The project uses different Docker Compose configurations:
- `docker-compose.dev.yml` - Development with hot reloading
- `docker-compose.prod.yml` - Production with NGINX, SSL, and full monitoring

Networks are properly isolated between frontend/backend and monitoring services.

