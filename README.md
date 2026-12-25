# AI-LMS – AI-Powered Learning Management System

An intelligent, scalable, and modern Learning Management System (LMS) built with **Go, Gin, PostgreSQL, Redis, RabbitMQ, and Generative AI**.

AI-LMS is designed to transform traditional online learning through AI-powered tutoring, personalized learning experiences, automated assessments, intelligent content recommendations, and real-time student engagement.

The platform follows Clean Architecture principles, modular design, and scalable backend engineering practices.

---

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Project Structure](#project-structure)
- [Core Modules](#core-modules)
- [AI Architecture](#ai-architecture)
- [Database Design](#database-design)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Environment Configuration](#environment-configuration)
- [Running the Application](#running-the-application)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Docker Deployment](#docker-deployment)
- [Security](#security)
- [Development Roadmap](#development-roadmap)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

AI-LMS is a backend-focused educational platform designed to support students, instructors, and administrators through a centralized learning ecosystem.

The system combines traditional LMS functionality with modern AI capabilities.

### Platform Users

| Role        | Responsibilities                                              |
| ----------- | ------------------------------------------------------------- |
| Super Admin | Platform configuration and administration                     |
| Admin       | User, course, and platform management                         |
| Instructor  | Course creation, lessons, assessments, and student monitoring |
| Student     | Course enrollment, learning, assessments, and AI assistance   |

### Project Goals

- Build a scalable and maintainable LMS backend.
- Provide personalized AI-powered learning assistance.
- Automate quiz generation and assessment workflows.
- Support multiple AI providers.
- Implement secure authentication and authorization.
- Enable asynchronous background processing.
- Support real-time communication and notifications.

---

## Key Features

### 1. Authentication & Authorization

- User registration and login.
- JWT access and refresh tokens.
- Secure password hashing with Argon2id.
- Role-Based Access Control (RBAC).
- Email verification.
- Password reset.
- Session management.
- Account activation and suspension.

### 2. User Management

- Student management.
- Instructor management.
- Administrator management.
- User profile management.
- Profile image uploads.
- User search and filtering.
- Pagination and sorting.
- Account activity tracking.

### 3. Course Management

- Course creation and management.
- Course categories and tags.
- Curriculum management.
- Section and lesson management.
- Video-based lessons.
- Learning materials and attachments.
- Course publishing workflow.
- Course reviews and ratings.
- Instructor course assignment.

### 4. Enrollment Management

- Student course enrollment.
- Enrollment approval.
- Enrollment status tracking.
- Learning progress tracking.
- Lesson completion tracking.
- Course completion.
- Certificate generation.

### 5. Assessment & Examination

- Quiz creation and management.
- Multiple-choice questions.
- True/False questions.
- Short-answer questions.
- Question banks.
- Timed examinations.
- Automated grading.
- Assessment submissions.
- Student performance tracking.

### 6. AI-Powered Learning

- AI virtual tutor.
- AI quiz generation.
- AI-powered question explanations.
- Personalized learning recommendations.
- Learning content summarization.
- Context-aware question answering.
- Student performance analysis.
- Adaptive learning assistance.

### 7. RAG – Retrieval-Augmented Generation

- Document ingestion.
- PDF and text extraction.
- Intelligent text chunking.
- Embedding generation.
- Vector similarity search.
- Hybrid retrieval.
- Context-aware AI responses.
- Course-specific knowledge retrieval.

### 8. Notification System

- Email notifications.
- Course enrollment notifications.
- Assessment reminders.
- Assignment notifications.
- Learning progress notifications.
- Background notification processing.

### 9. Payment Management

- Payment processing integration.
- Course purchase management.
- Subscription management.
- Payment transaction tracking.
- Payment status management.
- Payment history.

### 10. Real-Time Communication

- WebSocket connection management.
- Real-time notifications.
- AI tutoring communication.
- Live learning events.

---

## Technology Stack

| Category                | Technologies              |
| ----------------------- | ------------------------- |
| Language                | Go (Golang)               |
| Backend Framework       | Gin                       |
| ORM                     | GORM                      |
| Database                | PostgreSQL                |
| Cache                   | Redis                     |
| Message Broker          | RabbitMQ                  |
| Authentication          | JWT                       |
| Password Hashing        | Argon2id                  |
| Authorization           | RBAC                      |
| AI Providers            | OpenAI, Anthropic, Gemini |
| AI Architecture         | RAG, AI Agents            |
| Vector Search           | pgvector                  |
| Object Storage          | AWS S3 / MinIO            |
| Real-Time Communication | WebSocket                 |
| API Documentation       | OpenAPI / Swagger         |
| Logging                 | Structured Logging        |
| Metrics                 | Prometheus                |
| Distributed Tracing     | OpenTelemetry             |
| Containerization        | Docker                    |
| Orchestration           | Kubernetes                |
| Testing                 | Go Testing                |
| Version Control         | Git / GitHub              |

---

## System Architecture

The application follows a modular Clean Architecture approach.

```text
                    CLIENT APPLICATIONS
                            |
                            v
                     GIN HTTP SERVER
                            |
                     MIDDLEWARE LAYER
                  (Auth, RBAC, Rate Limit)
                            |
                            v
                     HANDLER LAYER
                            |
                            v
                      SERVICE LAYER
                            |
             +--------------+--------------+
             |              |              |
             v              v              v
        REPOSITORY      AI MODULE      QUEUE MODULE
             |              |              |
             v              v              v
         PostgreSQL      AI PROVIDERS    RabbitMQ
             |          (OpenAI, etc.)      |
             v              |              v
           Redis            v         Background Worker
                         RAG / Agents
                            |
                            v
                       Vector Search
```

### Architectural Principles

- Separation of concerns.
- Dependency inversion.
- Interface-based design.
- Repository pattern.
- Service-oriented business logic.
- Modular AI provider integration.
- Asynchronous background processing.
- Centralized error handling.
- Scalable infrastructure design.

---

## Project Structure

```text
ai-lms/
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── migrate/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── server/
│   ├── middleware/
│   ├── database/
│   │   └── migrations/
│   ├── domain/
│   ├── repository/
│   ├── service/
│   ├── handler/
│   ├── ai/
│   │   ├── provider/
│   │   ├── rag/
│   │   ├── agents/
│   │   └── safety/
│   ├── queue/
│   ├── storage/
│   ├── ws/
│   ├── observability/
│   └── pkg/
│       ├── response/
│       ├── validator/
│       ├── errors/
│       ├── pagination/
│       └── crypto/
│
├── api/
│   └── openapi/
│       └── openapi.yaml
│
├── deployments/
│   ├── docker/
│   └── k8s/
│
├── configs/
├── scripts/
├── tests/
│   ├── integration/
│   └── load/
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## Core Modules

| Module        | Responsibility                      |
| ------------- | ----------------------------------- |
| Auth          | Authentication and authorization    |
| User          | User and profile management         |
| Course        | Course and curriculum management    |
| Enrollment    | Enrollment and progress tracking    |
| Assessment    | Quizzes, exams, and grading         |
| AI            | AI provider integrations and agents |
| RAG           | Document ingestion and retrieval    |
| Payment       | Payments and subscriptions          |
| Notification  | Email and system notifications      |
| Queue         | Asynchronous background jobs        |
| Storage       | File and document management        |
| WebSocket     | Real-time communication             |
| Observability | Logging, metrics, and tracing       |

---

## AI Architecture

AI-LMS supports a provider-independent AI architecture.

### Supported AI Providers

- OpenAI
- Anthropic Claude
- Google Gemini

### AI Tutor Workflow

1. Student submits a question.
2. The system validates and processes the request.
3. RAG retrieves relevant course materials.
4. Relevant context is prepared.
5. The selected AI provider generates a response.
6. Safety checks are applied.
7. The response is returned to the student.

### RAG Pipeline

```text
Course Documents
       |
       v
Document Ingestion
       |
       v
Text Extraction
       |
       v
Text Chunking
       |
       v
Embedding Generation
       |
       v
Vector Database
       |
       v
Hybrid Retrieval
       |
       v
Context Construction
       |
       v
LLM Generation
       |
       v
Context-Aware Response
```

---

## Database Design

The primary database is PostgreSQL.

### Core Entities

- Users
- Roles
- Permissions
- Courses
- Categories
- Lessons
- Sections
- Enrollments
- Learning Progress
- Assessments
- Questions
- Answers
- Submissions
- Certificates
- AI Conversations
- AI Messages
- Documents
- Embeddings
- Payments
- Notifications

### Infrastructure Responsibilities

| Component  | Purpose                                    |
| ---------- | ------------------------------------------ |
| PostgreSQL | Persistent relational data                 |
| Redis      | Caching, rate limiting, and temporary data |
| RabbitMQ   | Asynchronous job processing                |
| pgvector   | Vector similarity search                   |
| S3 / MinIO | Document and media storage                 |

---

## Prerequisites

Install the following tools before running the application:

- Go 1.23+
- PostgreSQL 16+
- Redis 7+
- RabbitMQ 3+
- Docker and Docker Compose
- Git

You will also need API credentials for whichever AI providers you choose to enable.

---

## Installation

### 1. Clone Repository

```bash
git clone https://github.com/alive1258/ai-lms.git

cd ai-lms
```

### 2. Initialize Go Dependencies

```bash
go mod tidy
```

### 3. Configure Environment Variables

Create your local environment file:

```bash
cp .env.example .env
```

On Windows Git Bash, the same command works.

### 4. Start Infrastructure

```bash
docker compose -f deployments/docker/docker-compose.yml up -d
```

### 5. Run Database Migrations

```bash
go run cmd/migrate/main.go
```

### 6. Start API Server

```bash
go run cmd/api/main.go
```

### 7. Start Background Worker

Open another terminal:

```bash
go run cmd/worker/main.go
```

---

## Environment Configuration

Example environment variables:

```env
APP_NAME=AI-LMS
APP_ENV=development
APP_PORT=8080

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_NAME=ai_lms
DATABASE_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

RABBITMQ_URL=amqp://guest:guest@localhost:5672/

JWT_SECRET=replace_with_a_secure_secret
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=168h

OPENAI_API_KEY=
ANTHROPIC_API_KEY=
GEMINI_API_KEY=

AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_REGION=ap-southeast-1
AWS_S3_BUCKET=ai-lms-storage

LOG_LEVEL=debug
```

Never commit real API keys, credentials, or production secrets to GitHub.

---

## Running the Application

### Development Mode

```bash
go run cmd/api/main.go
```

### Background Worker

```bash
go run cmd/worker/main.go
```

### Migration Runner

```bash
go run cmd/migrate/main.go
```

### Build Application

```bash
go build -o bin/api ./cmd/api
```

### Run Tests

```bash
go test ./...
```

### Run Tests with Race Detection

```bash
go test -race ./...
```

---

## API Documentation

The API specification is maintained using OpenAPI.

```text
api/openapi/openapi.yaml
```

Suggested API route organization:

| Module         | Endpoint Prefix         |
| -------------- | ----------------------- |
| Authentication | `/api/v1/auth`          |
| Users          | `/api/v1/users`         |
| Courses        | `/api/v1/courses`       |
| Categories     | `/api/v1/categories`    |
| Lessons        | `/api/v1/lessons`       |
| Enrollments    | `/api/v1/enrollments`   |
| Assessments    | `/api/v1/assessments`   |
| Submissions    | `/api/v1/submissions`   |
| AI Tutor       | `/api/v1/ai/tutor`      |
| AI Quiz        | `/api/v1/ai/quizzes`    |
| Payments       | `/api/v1/payments`      |
| Notifications  | `/api/v1/notifications` |

Base URL:

```text
http://localhost:8080/api/v1
```

---

## Testing

Testing strategy includes:

- Unit testing.
- Service layer testing.
- Repository testing.
- HTTP handler testing.
- Database integration testing.
- Authentication and authorization testing.
- AI provider integration testing.
- RAG retrieval testing.
- Queue consumer testing.
- Load and performance testing.

Run all tests:

```bash
go test ./...
```

Generate coverage:

```bash
go test -coverprofile=coverage.out ./...

go tool cover -html=coverage.out
```

---

## Docker Deployment

Build the application:

```bash
docker build -f deployments/docker/Dockerfile -t ai-lms:latest .
```

Start services:

```bash
docker compose -f deployments/docker/docker-compose.yml up -d
```

Stop services:

```bash
docker compose -f deployments/docker/docker-compose.yml down
```

---

## Security

Security is an important part of the platform.

The planned security implementation includes:

- JWT-based authentication.
- Argon2id password hashing.
- Role-Based Access Control.
- Request validation.
- Redis-based rate limiting.
- Secure refresh token rotation.
- SQL injection prevention through parameterized queries.
- AI prompt injection protection.
- Sensitive information redaction.
- Environment-based secrets management.
- Secure file upload validation.

---

## Development Roadmap

- [ ] Project initialization and architecture.
- [ ] Environment configuration.
- [ ] PostgreSQL and Redis integration.
- [ ] Database migrations.
- [ ] Authentication and authorization.
- [ ] User management.
- [ ] Course and curriculum management.
- [ ] Enrollment management.
- [ ] Learning progress tracking.
- [ ] Assessment and quiz management.
- [ ] Automated grading.
- [ ] AI provider integrations.
- [ ] Document ingestion pipeline.
- [ ] Embedding generation and vector search.
- [ ] AI-powered virtual tutor.
- [ ] AI quiz generation.
- [ ] Personalized learning recommendations.
- [ ] RabbitMQ background workers.
- [ ] Notification management.
- [ ] Payment integration.
- [ ] S3 / MinIO storage.
- [ ] WebSocket communication.
- [ ] Prometheus metrics.
- [ ] OpenTelemetry tracing.
- [ ] Integration and load testing.
- [ ] Docker deployment.
- [ ] Kubernetes deployment.
- [ ] Production readiness and optimization.

---

## Contributing

Contributions, suggestions, and feedback are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Implement your changes.
4. Write or update tests.
5. Commit your changes using Conventional Commits.
6. Push your branch.
7. Open a Pull Request.

Example:

```bash
git checkout -b feature/ai-tutor

git add .

git commit -m "feat(ai): implement context-aware AI tutor"

git push origin feature/ai-tutor
```

---

## License

This project is licensed under the MIT License.

See the `LICENSE` file for details.

---

## Author

**Zamirul Kabir**

Full-Stack Developer | Backend Engineer | Software Engineer

- GitHub: https://github.com/alive1258
- LinkedIn: https://www.linkedin.com/in/zamirul-kabir-575a41279/
- Portfolio: https://alive1258.github.io/portfolio-zamirul-kabir

---

**AI-LMS – Making Learning Smarter Through Artificial Intelligence.**

Built with Go, modern backend engineering, and Generative AI.
