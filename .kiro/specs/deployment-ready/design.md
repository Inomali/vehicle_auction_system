# Design Document: Deployment Ready

## Overview

This document describes the architecture and technical design for making the Vehicle Auction System deployment-ready. It covers frontend form validation schemas, loading/error state patterns, responsive design approach, missing pages, Swagger API documentation integration, Docker containerization of the frontend, full-stack Docker Compose orchestration, and Nginx reverse proxy configuration.

## Architecture

The deployment-ready architecture introduces three major layers:

1. **Frontend Completeness Layer** — Zod validation schemas, react-hook-form integration, error boundaries, loading states, responsive utilities, and missing pages
2. **API Documentation Layer** — swaggo/swag annotations on Go handlers generating OpenAPI spec served via Swagger UI
3. **Container Orchestration Layer** — Frontend Dockerfile, updated Docker Compose with all services, and Nginx reverse proxy

```
┌─────────────────────────────────────────────────────────┐
│                    Host Machine                          │
│  Port 80/443 exposed                                    │
│  ┌───────────────────────────────────────────────────┐  │
│  │              Nginx Reverse Proxy                   │  │
│  │  /api/* → backend:8080                            │  │
│  │  /ws/*  → backend:8080 (WebSocket upgrade)        │  │
│  │  /swagger/* → backend:8080                        │  │
│  │  /uploads/* → backend:8080                        │  │
│  │  /*     → frontend:3000                           │  │
│  └───────────────────────────────────────────────────┘  │
│           │                        │                     │
│  ┌────────▼────────┐    ┌─────────▼─────────┐          │
│  │  Frontend:3000  │    │  Backend:8080      │          │
│  │  Next.js 16     │    │  Go/Gin            │          │
│  │  Standalone     │    │  + Swagger UI      │          │
│  └─────────────────┘    └─────────┬──────────┘          │
│                                   │                      │
│                    ┌──────────────┼──────────────┐       │
│                    │              │              │       │
│           ┌───────▼───┐  ┌──────▼──────┐              │
│           │ PostgreSQL │  │    Redis    │              │
│           │    :5432   │  │   :6379    │              │
│           └────────────┘  └────────────┘              │
└─────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### 1. Frontend Validation Schemas

All validation schemas live in `src/lib/validations/` with one file per domain. They use zod v4 with `@hookform/resolvers` for react-hook-form integration.

**File Structure:**
```
src/lib/validations/
├── auth.ts          # loginSchema, registerSchema, changePasswordSchema
├── plate.ts         # createPlateSchema, updatePlateSchema
├── auction.ts       # createAuctionSchema
├── bid.ts           # placeBidSchema, depositSchema
├── profile.ts       # editProfileSchema, documentUploadSchema
└── index.ts         # re-exports all schemas
```

**Schema Pattern (TypeScript):**
```typescript
import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().min(1, "Email majburiy").email("Email formati noto'g'ri"),
  password: z.string().min(8, "Parol kamida 8 belgi bo'lishi kerak"),
});

export type LoginFormData = z.infer<typeof loginSchema>;

export const registerSchema = z.object({
  full_name: z.string().min(2, "Ism kamida 2 belgi").max(100, "Ism 100 belgidan oshmasin"),
  email: z.string().min(1, "Email majburiy").email("Email formati noto'g'ri"),
  phone: z.string().regex(/^\+998\d{9}$/, "Telefon formati: +998XXXXXXXXX"),
  password: z.string().min(8, "Parol kamida 8 belgi"),
  confirmPassword: z.string(),
}).refine((data) => data.password === data.confirmPassword, {
  message: "Parollar mos kelmaydi",
  path: ["confirmPassword"],
});

export type RegisterFormData = z.infer<typeof registerSchema>;

export const createAuctionSchema = z.object({
  plate_id: z.string().uuid("Raqam tanlanishi shart"),
  starting_price: z.number().min(100000, "Minimal narx 100,000 so'm"),
  minimum_step: z.number().min(10000, "Minimal qadam 10,000 so'm"),
  start_time: z.string().min(1, "Boshlanish vaqti majburiy"),
  end_time: z.string().min(1, "Tugash vaqti majburiy"),
}).refine((data) => {
  if (data.start_time && data.end_time) {
    return new Date(data.end_time) > new Date(data.start_time);
  }
  return true;
}, { message: "Tugash vaqti boshlanishdan keyin bo'lishi kerak", path: ["end_time"] });

export type CreateAuctionFormData = z.infer<typeof createAuctionSchema>;
```

**Form Component Pattern (TypeScript/React):**
```typescript
"use client";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { loginSchema, type LoginFormData } from "@/lib/validations/auth";

export function LoginForm() {
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (data: LoginFormData) => {
    // API call only reached if zod validation passes
    await login(data);
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      <input {...register("email")} />
      {errors.email && <p className="text-red-500 text-sm mt-1">{errors.email.message}</p>}
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Kirish..." : "Kirish"}
      </button>
    </form>
  );
}
```

### 2. Loading and Error State Components

**File Structure:**
```
src/components/ui/
├── Spinner.tsx          # Reusable spinner component
├── Skeleton.tsx         # Skeleton loader component
├── ErrorMessage.tsx     # Inline error with retry
├── ErrorBoundary.tsx    # Page-level error boundary
└── LoadingButton.tsx    # Button with loading state
```

**Error Boundary Pattern (TypeScript/React):**
```typescript
"use client";
import { Component, type ReactNode } from "react";
import Link from "next/link";

interface Props { children: ReactNode; }
interface State { hasError: boolean; }

export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="flex flex-col items-center justify-center min-h-[50vh] p-8">
          <h2 className="text-xl font-semibold mb-4">Kutilmagan xatolik yuz berdi</h2>
          <p className="text-gray-600 mb-4">Sahifani qayta yuklang yoki bosh sahifaga qayting.</p>
          <Link href="/" className="text-blue-600 hover:underline">Bosh sahifaga qaytish</Link>
        </div>
      );
    }
    return this.props.children;
  }
}
```

**API Error Hook Pattern (TypeScript):**
```typescript
import { useQuery, type UseQueryOptions } from "@tanstack/react-query";
import { toast } from "sonner";
import { AxiosError } from "axios";

export function useApiQuery<T>(options: UseQueryOptions<T, AxiosError>) {
  return useQuery({
    ...options,
    // onError handled via meta or query client default
  });
}

// In QueryClient config (providers.tsx):
// defaultOptions.mutations.onError displays toast with API error message
```

### 3. Responsive Design Approach

The responsive design uses TailwindCSS 4 responsive prefixes with a mobile-first approach:

- **Mobile**: Default styles (320px+)
- **Tablet**: `md:` prefix (768px+)  
- **Desktop**: `lg:` prefix (1024px+)

**Navbar with Mobile Menu (TypeScript/React):**
```typescript
"use client";
import { useState } from "react";
import { Menu, X } from "lucide-react";

export function ResponsiveNavbar() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  return (
    <header className="sticky top-0 z-50 border-b bg-white/95 backdrop-blur">
      <div className="container mx-auto flex h-16 items-center justify-between px-4">
        {/* Logo */}
        {/* Desktop nav - hidden on mobile */}
        <nav className="hidden md:flex items-center gap-6">...</nav>
        {/* Mobile hamburger - visible only below md */}
        <button className="md:hidden p-2" onClick={() => setMobileMenuOpen(!mobileMenuOpen)}>
          {mobileMenuOpen ? <X /> : <Menu />}
        </button>
      </div>
      {/* Mobile dropdown */}
      {mobileMenuOpen && (
        <nav className="md:hidden border-t px-4 py-3 space-y-2">...</nav>
      )}
    </header>
  );
}
```

**Grid Layout Pattern:**
```typescript
// Single column on mobile, 2 on tablet, 3 on desktop
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 md:gap-6">
  {auctions.map(a => <AuctionCard key={a.id} auction={a} />)}
</div>
```

### 4. Missing Pages

**Home/Landing Page** (`src/app/page.tsx`):
- Hero section with CTA
- Featured active auctions (fetched from API)
- Platform statistics (total auctions, users, completed sales)
- How-it-works section

**404 Page** (`src/app/not-found.tsx`):
- Uses Next.js `not-found.tsx` convention
- Displays friendly message in Uzbek
- Link back to home page
- No client-side JS errors

### 5. Swagger Integration

**Dependencies to add:**
```
go get github.com/swaggo/swag/cmd/swag@latest
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
```

**Main file annotation:**
```go
// @title Vehicle Auction System API
// @version 1.0
// @description API for vehicle license plate auctions
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}"
```

**Handler annotation pattern:**
```go
// Register godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 201 {object} ApiResponse{data=AuthResponse}
// @Failure 400 {object} ApiResponse{error=ErrorDetail}
// @Failure 409 {object} ApiResponse{error=ErrorDetail}
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) { ... }
```

**Generate command:** `swag init -g cmd/server/main.go -o docs/`

**Route registration:**
```go
import (
  swaggerFiles "github.com/swaggo/files"
  ginSwagger "github.com/swaggo/gin-swagger"
  _ "vehicle_auction_system/docs" // swagger docs
)

router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
```

### 6. Frontend Dockerfile

```dockerfile
# Build stage
FROM node:20-alpine AS builder
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_API_URL=${NEXT_PUBLIC_API_URL}

RUN npm run build

# Runtime stage
FROM node:20-alpine AS runner
WORKDIR /app

ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs

EXPOSE 3000
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

CMD ["node", "server.js"]
```

**next.config.ts modification:**
```typescript
const nextConfig = {
  output: "standalone",
};
```

### 7. Docker Compose (Full Stack)

The root-level `docker-compose.yml` at the workspace root orchestrates all services:

```yaml
services:
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
    depends_on:
      backend:
        condition: service_healthy
      frontend:
        condition: service_healthy
    restart: unless-stopped
    networks:
      - auction-network

  backend:
    build:
      context: ./vehicle_auction_system
      dockerfile: Dockerfile
    environment:
      - APP_ENV=production
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    volumes:
      - uploads_data:/app/uploads
      - ./vehicle_auction_system/configs/config.docker.yaml:/app/configs/config.yaml
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 3
      start_period: 10s
    restart: unless-stopped
    networks:
      - auction-network

  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      args:
        NEXT_PUBLIC_API_URL: /api/v1
    depends_on:
      backend:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000"]
      interval: 10s
      timeout: 5s
      retries: 3
      start_period: 15s
    restart: unless-stopped
    networks:
      - auction-network

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: auction_user
      POSTGRES_PASSWORD: auction_secret_password
      POSTGRES_DB: vehicle_auction
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./vehicle_auction_system/migrations/init.sql:/docker-entrypoint-initdb.d/01_init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U auction_user -d vehicle_auction"]
      interval: 5s
      timeout: 5s
      retries: 5
    restart: unless-stopped
    networks:
      - auction-network

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5
    restart: unless-stopped
    networks:
      - auction-network

volumes:
  postgres_data:
  redis_data:
  uploads_data:

networks:
  auction-network:
    driver: bridge
```

### 8. Nginx Configuration

**File location:** `nginx/nginx.conf`

```nginx
worker_processes auto;

events {
    worker_connections 1024;
}

http {
    include mime.types;
    default_type application/octet-stream;

    sendfile on;
    keepalive_timeout 65;

    # Gzip compression
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml;

    upstream backend {
        server backend:8080;
    }

    upstream frontend {
        server frontend:3000;
    }

    server {
        listen 80;
        server_name _;

        client_max_body_size 20M;

        # Proxy headers for all locations
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # API routes
        location /api/ {
            proxy_pass http://backend;
        }

        # WebSocket routes
        location /ws/ {
            proxy_pass http://backend;
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection "upgrade";
            proxy_read_timeout 86400s;
            proxy_send_timeout 86400s;
        }

        # Swagger documentation
        location /swagger/ {
            proxy_pass http://backend;
        }

        # Static uploads
        location /uploads/ {
            proxy_pass http://backend;
        }

        # Frontend (default)
        location / {
            proxy_pass http://frontend;
        }
    }
}
```

## Data Models

### Validation Schema Types

All zod schemas produce TypeScript types via `z.infer<>`. These align with the existing `src/types/index.ts` interfaces:

| Schema | Fields | Constraints |
|--------|--------|-------------|
| `loginSchema` | email, password | email format, min 8 chars |
| `registerSchema` | full_name, email, phone, password, confirmPassword | phone regex, password match refinement |
| `changePasswordSchema` | current_password, new_password, confirm_password | min 8, match refinement |
| `editProfileSchema` | full_name, phone | phone regex |
| `createPlateSchema` | region_id, plate_number, description | region > 0, plate regex, max 500 |
| `createAuctionSchema` | plate_id, starting_price, minimum_step, start_time, end_time | uuid, min values, date refinement |
| `placeBidSchema` | auction_id, amount | uuid, positive number |
| `documentUploadSchema` | file | file type/size check |

### Docker Network Topology

| Service | Internal Port | External Port | Network Alias |
|---------|--------------|---------------|---------------|
| Nginx | 80 | 80 | nginx |
| Backend | 8080 | — | backend |
| Frontend | 3000 | — | frontend |
| PostgreSQL | 5432 | — | postgres |
| Redis | 6379 | — | redis |

## Error Handling

### Frontend Error Strategy

1. **Form validation errors**: Displayed inline via react-hook-form `errors` object, cleared on valid input change
2. **API 4xx/5xx errors**: Displayed via `sonner` toast with the `error.message` from API response
3. **Network errors**: Displayed inline with a "Qayta urinish" (Retry) button that re-triggers the query
4. **Unhandled exceptions**: Caught by `ErrorBoundary` component wrapping page content in the main layout
5. **Mutation loading**: Buttons show spinner and get `disabled` attribute to prevent double-submission

### Backend Error Handling (Swagger)

All error responses follow the existing `ApiResponse` wrapper:
```go
type ApiResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorDetail `json:"error,omitempty"`
}

type ErrorDetail struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Detail  string `json:"detail,omitempty"`
}
```

### Docker Health Check Recovery

- All services have `restart: unless-stopped` policy
- Health checks enable Docker to detect failures and trigger restarts
- Service dependencies with `condition: service_healthy` prevent cascading startup failures
- Backend waits for Postgres + Redis healthy; Frontend waits for Backend healthy; Nginx waits for both Backend + Frontend healthy

## File Structure Summary

```
vehicle_auction_system/           (workspace root)
├── docker-compose.yml            (NEW - full stack orchestration)
├── nginx/
│   └── nginx.conf                (NEW - reverse proxy config)
├── frontend/
│   ├── Dockerfile                (NEW - multi-stage frontend build)
│   ├── next.config.ts            (MODIFIED - add output: "standalone")
│   ├── src/
│   │   ├── lib/validations/
│   │   │   ├── auth.ts           (NEW)
│   │   │   ├── plate.ts          (NEW)
│   │   │   ├── auction.ts        (NEW)
│   │   │   ├── bid.ts            (NEW)
│   │   │   ├── profile.ts        (NEW)
│   │   │   └── index.ts          (NEW)
│   │   ├── components/ui/
│   │   │   ├── Spinner.tsx       (NEW)
│   │   │   ├── Skeleton.tsx      (NEW)
│   │   │   ├── ErrorMessage.tsx  (NEW)
│   │   │   ├── ErrorBoundary.tsx (NEW)
│   │   │   └── LoadingButton.tsx (NEW)
│   │   ├── app/
│   │   │   ├── page.tsx          (MODIFIED - full landing page)
│   │   │   ├── not-found.tsx     (NEW - 404 page)
│   │   │   ├── (auth)/login/page.tsx     (MODIFIED - zod + react-hook-form)
│   │   │   ├── (auth)/register/page.tsx  (MODIFIED - zod + react-hook-form)
│   │   │   └── (main)/...        (MODIFIED - all pages get loading/error/responsive)
│   │   └── components/layout/
│   │       └── Navbar.tsx        (MODIFIED - mobile hamburger menu)
└── vehicle_auction_system/
    ├── cmd/server/main.go        (MODIFIED - swagger annotations + route)
    ├── docs/                     (GENERATED - swag init output)
    │   ├── docs.go
    │   ├── swagger.json
    │   └── swagger.yaml
    └── internal/
        ├── auth/handler.go       (MODIFIED - swagger annotations)
        ├── user/handler.go       (MODIFIED - swagger annotations)
        ├── plate/handler.go      (MODIFIED - swagger annotations)
        ├── auction/handler.go    (MODIFIED - swagger annotations)
        ├── bid/handler.go        (MODIFIED - swagger annotations)
        ├── payment/handler.go    (MODIFIED - swagger annotations)
        ├── notification/handler.go (MODIFIED - swagger annotations)
        └── admin/handler.go      (MODIFIED - swagger annotations)
```

## Testing Strategy

### Unit Tests
- **Validation schemas**: Each zod schema tested with valid/invalid inputs to verify constraint enforcement
- **Error handling utilities**: Test error extraction from various API response shapes
- **Component rendering**: Snapshot and interaction tests for UI components (ErrorBoundary, LoadingButton, Skeleton)

### Integration Tests
- **Form submission flows**: Test full form → validation → API call → success/error handling cycle
- **Page completeness**: Verify each page renders with mocked API data and handles loading/error states
- **Admin panel**: Verify data tables with pagination, search, and actions work end-to-end

### Infrastructure Tests (Smoke)
- **Docker build**: Verify frontend and backend Dockerfiles produce valid images
- **Docker Compose**: Verify all services start, connect, and respond to health checks
- **Nginx routing**: Verify correct upstream selection for each path prefix
- **Swagger generation**: Verify `swag init` produces valid OpenAPI spec with all endpoints documented

### Property-Based Tests
- Zod schema validation: Generate random valid/invalid inputs to verify schema correctness
- Nginx routing logic: Generate random paths to verify correct upstream selection
- API error handling: Generate random error responses to verify message extraction

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Zod schema validation rejects all invalid form data

*For any* form input data that violates the defined constraints of a zod schema (wrong type, missing required field, out of range, regex mismatch), calling `schema.safeParse(data)` SHALL return `success: false` with at least one error in the issues array, and the corresponding form SHALL NOT invoke the API submission handler.

**Validates: Requirements 1.1, 1.4**

### Property 2: Zod schema validation accepts all valid form data

*For any* form input data that conforms to all constraints of a zod schema (correct types, all required fields present, within range, matching regex), calling `schema.safeParse(data)` SHALL return `success: true` with the parsed data matching the input structure.

**Validates: Requirements 1.1**

### Property 3: API error status codes produce user-visible error messages

*For any* HTTP response with a status code in the range 400–599 and a JSON body containing an `error.message` field, the frontend error handling layer SHALL extract and display that message to the user via toast notification.

**Validates: Requirements 2.3**

### Property 4: Invalid routes render 404 page

*For any* URL path that does not match a defined Next.js route in the application, the system SHALL render the custom not-found page containing a navigation link to the home page, without triggering JavaScript errors.

**Validates: Requirements 4.2, 4.4**

### Property 5: Nginx routes requests to correct upstream by path prefix

*For any* HTTP request, the Nginx configuration SHALL route the request to the backend service if the path starts with `/api/`, `/ws/`, `/swagger/`, or `/uploads/`, and to the frontend service for all other paths. WebSocket requests to `/ws/` paths SHALL additionally include Upgrade and Connection headers.

**Validates: Requirements 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7**

### Property 6: Swagger spec documents all API endpoints

*For any* API endpoint defined in the backend route registration (auth, user, plate, auction, bid, payment, notification, admin modules), the generated OpenAPI spec SHALL contain a corresponding path entry with documented request parameters, response schemas, and applicable security requirements.

**Validates: Requirements 6.3, 6.4, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 7.9**
