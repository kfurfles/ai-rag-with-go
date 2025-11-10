# ETL-AI

> A production-grade RAG system built from scratch to demonstrate expertise in Go, distributed systems, and modern AI architecture.

## About This Project

This is a **technical showcase** demonstrating how to build enterprise-level RAG (Retrieval-Augmented Generation) systems. From distributed data extraction to advanced semantic search, every component is designed with production patterns in mind.

**Purpose:** Educational + Portfolio | **Focus:** Go + ETL + AI/RAG

## Core Capabilities

### 1. Distributed Data Extraction (ETL)
- **Web scraping** with fault-tolerant workflows (Temporal.io)
- **Durable execution**: automatic retries, checkpoints, resumability
- **S3-compatible storage** (MinIO) for raw HTML, JSON, and processed text
- **Structured data pipeline**: HTML → JSON → Embeddings

### 2. Vector Search & RAG
- **Semantic embeddings** using Gemini API and Ollama (local LLMs)
- **Vector database** (Qdrant) with payload filtering and hybrid search
- **OpenAI-compatible API** for LLM integrations (OpenWebUI, etc.)
- **Multi-level RAG progression** (N1-N7): from baseline to SOTA

### 3. Production Infrastructure
- **Containerized stack** (Docker Compose, multi-stage builds)
- **Health checks** and graceful degradation
- **Observable workflows** via Temporal UI
- **RESTful API** with structured logging

## Technical Highlights

### Go Expertise
- **Concurrent workflows** with goroutines and channels
- **Context propagation** for cancellation and timeouts
- **Robust error handling** with typed errors and retry logic
- **Clean architecture**: separation of concerns (CLI, flows, workers, API)
- **Dependency injection** for testability

### ETL Pipeline
```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐    ┌──────────────┐
│   Scraper   │───▶│    MinIO     │───▶│  Embedding  │───▶│    Qdrant    │
│  (Temporal) │    │ (Raw + JSON) │    │  Generator  │    │ (Vector DB)  │
└─────────────┘    └──────────────┘    └─────────────┘    └──────────────┘
      ↓                                        ↓                    ↓
  Workflows                             AI Processing         Semantic Search
  Checkpoints                           Task Types            Payload Filter
  Retry Logic                           Normalization         Collections
```

**Key Patterns:**
- **Temporal workflows**: durable, long-running, observable
- **Checkpoint system**: resume from last successful state
- **Activity isolation**: testable, composable units of work
- **S3 storage**: versioned, immutable data lake

### RAG Architecture (JSON-first)

Progressive complexity from baseline to state-of-the-art:

| Level | Focus | Key Techniques |
|-------|-------|----------------|
| **N1** | Baseline | Direct embeddings, cosine similarity |
| **N2** | Preprocessing | Schema normalization, field filtering |
| **N3** | Chunking | Semantic fragmentation, parent-child |
| **N4** | Enrichment | Text expansion, metadata injection |
| **N5** | Hybrid Search | Dense + sparse (BM25), RRF fusion |
| **N6** | Multi-Vector | Late interaction, multiple views |
| **N7** | Orchestration | Multi-query, HyDE, reranking, agentic |

**Current Status:** ✅ N1 implemented | 🚧 N2 in progress

Each level builds upon the previous with measurable improvements in Precision@K, Recall@K, and MRR metrics.

### AI/ML Integration

**Embeddings:**
- **Task types**: document vs query (different prompts)
- **Normalization**: L2 norm for cosine similarity
- **Providers**: Gemini API (cloud) + Ollama (local)

**Vector Search:**
- **Qdrant**: HNSW index for fast ANN (Approximate Nearest Neighbor)
- **Payload filtering**: pre-filter before vector search
- **Collections**: isolated namespaces per data source

**API Design:**
- OpenAI-compatible endpoints
- Streaming responses
- Configurable retrieval strategies

## Technology Stack

### Backend
- **Go 1.24**: Primary language (concurrency, performance, simplicity)
- **Temporal.io**: Workflow orchestration (fault tolerance, observability)
- **Cobra**: CLI framework (commands, flags, help generation)

### Data Layer
- **MinIO**: S3-compatible object storage (raw data, processed files)
- **Qdrant**: Vector database (embeddings, similarity search)
- **PostgreSQL**: Temporal's persistence layer

### AI/ML
- **Gemini API**: Text embeddings and generation
- **Ollama**: Local LLM (mxbai-embed-large, llama3.2)

### Infrastructure
- **Docker + Docker Compose**: Multi-container orchestration
- **Nginx**: Frontend reverse proxy
- **Multi-stage builds**: Optimized image sizes

### Frontend
- **React + Vite**: Modern SPA
- **Bun**: Fast package manager and runtime

## Getting Started

### Prerequisites
- Docker Desktop
- Ollama (`ollama serve`)
- Gemini API key ([get here](https://aistudio.google.com/app/apikey))

### Quick Start

```bash
# Clone and start
git clone <your-repo>
cd etl-ai
make quick-start
```

The script will:
1. Create `.env` from template
2. Check Docker and Ollama
3. Build all services
4. Start the complete stack

```bash
# Run the complete ETL pipeline
make pipeline
```

This will:
1. Create Temporal namespaces
2. Execute web scraping
3. Generate embeddings
4. Open dashboards automatically

**Access:**
- API: http://localhost:4444
- Temporal UI: http://localhost:8080
- Qdrant Dashboard: http://localhost:6333/dashboard
- Frontend: http://localhost:3000

### API Usage

```bash
# Healthcheck
curl -s http://localhost:4444/health

# Embed and index a JSON document directly (minimal example)
curl -s -X POST http://localhost:4444/direct/json \
  -H "Content-Type: application/json" \
  -d '{
    "doc_id": "demo-1",
    "payload": { "source": "demo" },
    "text": "2-bedroom apartment, 65 sqm, São Paulo SP, starting price 250k BRL"
  }'

# Embed raw text (quick test)
curl -s -X POST http://localhost:4444/direct/text \
  -H "Content-Type: application/json" \
  -d '{ "text": "query: 2-bedroom apartment in São Paulo" }'
```

### Configuration

- `SERVER_PORT`: API port (default: 4444)
- `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_SSL`
- `GEMINI_API`: API key for embeddings/generation
- `OLLAMA_BASE_URL`, `OLLAMA_MODEL`: local embeddings provider
- `TEMPORAL_ADDRESS`: Temporal server address
- `QDRANT_HOST`, `QDRANT_PORT`
- `SITE_SOURCE_BASE_URL`, `SITE_SOURCE_NAME`, `SITE_SOURCE_NAMESPACE`

See `.env.example` for the complete list.

## Project Structure

```
etl-ai/
├── cmd/                        # Application entry points
│   └── main.go                 # CLI root
├── cli/                        # Command definitions (Cobra)
│   ├── worker.go               # Worker commands
│   ├── execute.go              # Execution commands
│   └── namespace.go            # Namespace management
├── flows/                      # Temporal workflows
│   ├── scraper/                # Web scraping workflow
│   │   ├── workflow.go         # Orchestration logic
│   │   ├── activity.go         # Work units
│   │   ├── fetch_links.go      # Link extraction
│   │   ├── fetch_property.go   # Property scraping
│   │   └── save_fs.go          # Storage operations
│   └── embeddings/nivel1/      # Embedding generation (Level 1)
│       ├── workflow.go
│       ├── activity.go
│       └── generate.go
├── api/                        # RAG API server
│   ├── handlers/               # HTTP handlers
│   ├── rag/                    # Retriever + Generator
│   │   ├── retriever.go        # Vector search
│   │   └── generator.go        # LLM integration
│   └── types/                  # OpenAI-compatible schemas
├── package/                    # Shared libraries
│   ├── ai/                     # AI client abstraction
│   │   ├── gemini.go
│   │   └── ollama.go
│   ├── databases/qdrant/       # Vector DB client
│   ├── fs/                     # Storage abstraction
│   │   ├── minio.go
│   │   └── memory.go
│   └── log/                    # Structured logging
├── config/                     # Configuration management
│   └── env.go                  # Environment variables
├── temporal/                   # Temporal client setup
├── scripts/                    # Automation scripts
│   ├── quick-start.sh          # One-command setup
│   └── pipeline.sh             # ETL orchestration
├── Dockerfile                  # API container (multi-stage)
├── docker-compose.yml          # Complete stack
└── Makefile                    # Development commands
```

## Key Commands

```bash
# Setup
make quick-start          # First-time setup
make pipeline             # Complete ETL pipeline

# Individual workflows
make namespace-create     # Create Temporal namespace
make scraper-worker       # Start scraping worker
make scraper-execute      # Run scraping (max-urls flag)
make nivel1-worker        # Start embedding worker
make nivel1-execute       # Generate embeddings (date flag)

# Docker operations
make docker-up            # Start all services
make docker-down          # Stop all services
make docker-logs          # View logs
make docker-logs-api      # API logs only
make docker-clean         # Remove volumes

# Development
go run cmd/main.go worker scraper --help
go run cmd/main.go execute nivel1 --date 2024-11-10
```

## Testing

```bash
# Run all tests with race detector and coverage
go test ./... -race -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Focus areas:
- Activity/unit tests for deterministic functions
- Workflow tests using Temporal test environment
- Integration tests for MinIO and Qdrant clients

## Design Decisions

### Why Temporal?
- **Durable execution**: survives process crashes
- **Built-in retries**: exponential backoff, max attempts
- **Observability**: visual workflow state in UI
- **Versioning**: deploy new code without breaking running workflows

### Why Qdrant?
- **Fast ANN search**: HNSW algorithm
- **Payload filtering**: pre-filter before vector search (saves compute)
- **Collections**: multi-tenancy support
- **JSON payloads**: store metadata alongside vectors

### Why MinIO?
- **S3-compatible**: easy migration to AWS/GCP
- **Versioning**: immutable data lake
- **Local development**: no cloud costs

### Why Go?
- **Concurrency**: goroutines for parallel processing
- **Performance**: compiled, low memory footprint
- **Simplicity**: easy to read, easy to maintain
- **Temporal SDK**: first-class support

## Roadmap

### ✅ Completed (Level 1)
- [x] Temporal workflow setup
- [x] Web scraping with checkpoints
- [x] MinIO integration (raw + JSON)
- [x] Embedding generation (Gemini + Ollama)
- [x] Qdrant collections and search
- [x] OpenAI-compatible API
- [x] Docker containerization
- [x] Frontend client

### 🚧 In Progress (Level 2)
- [ ] JSON schema normalization
- [ ] Field filtering and cleaning
- [ ] Preprocessing pipeline
- [ ] A/B testing framework (N1 vs N2)

### 📋 Planned
- [ ] Level 3: Contextual chunking
- [ ] Level 4: Text enrichment
- [ ] Level 5: Hybrid search (dense + BM25)
- [ ] Level 6: Multi-vector
- [ ] Level 7: Advanced orchestration
- [ ] Metrics dashboard (Precision@K, Recall@K)
- [ ] CI/CD pipeline
- [ ] Kubernetes manifests

## Limitations

- Educational focus: not battle-tested for high-scale production
- Security hardening is minimal (local development defaults)
- No SLA; external AI providers may change behavior/pricing
- Limited benchmark coverage (initial metrics in progress)

## Performance Considerations

- **Embeddings**: Batch processing (10-50 docs per call)
- **Vector search**: HNSW index (M=16, efConstruct=100)
- **Workflows**: Parallel activities when possible
- **Storage**: Immutable writes, no updates
- **API**: Connection pooling for Qdrant/MinIO

## Reliability & Observability

- **Retries & Backoff**: Activities use Temporal retry policies with exponential backoff
- **Idempotency**: Storage and upserts are designed for safe re-execution
- **Healthchecks**: Containers expose `/health` and Docker HEALTHCHECKs
- **Structured Logs**: JSON logs with request context and operation names
- **Tracing-ready**: Components designed to add tracing with minimal changes
- **Operational UI**: Temporal UI for real-time workflow visibility

## Skills Demonstrated

**Go Development:**
- Concurrent workflows, context management, error handling
- CLI design (Cobra), configuration management
- Testing (unit, integration, mocks)
- Clean architecture and dependency injection

**ETL Engineering:**
- Distributed workflows (Temporal)
- Checkpoint and resume logic
- Data lake design (MinIO/S3)
- Schema evolution and versioning

**AI/RAG Systems:**
- Vector embeddings (task types, normalization)
- Semantic search (ANN, HNSW)
- RAG pipeline (retrieval + generation)
- Prompt engineering and evaluation

**Infrastructure:**
- Docker (multi-stage builds, healthchecks)
- Container orchestration (Docker Compose)
- Service discovery and networking
- Observability (logs, traces, metrics)

## License

This is a personal educational project. Use it to learn, not for commercial purposes.
