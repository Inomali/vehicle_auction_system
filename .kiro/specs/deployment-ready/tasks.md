# Implementation Plan: Deployment Ready

## Overview

Make the Vehicle Auction System deployment-ready by completing frontend form validation with zod schemas, adding loading/error state UI components, implementing responsive design and missing pages, integrating Swagger API documentation on the backend, containerizing the frontend, orchestrating all services with Docker Compose, and configuring Nginx as a reverse proxy.

## Tasks

- [x] 1. Frontend validation schemas and form integration
  - [x] 1.1 Create validation schema files under `frontend/src/lib/validations/`
    - Create `auth.ts` with `loginSchema`, `registerSchema`, `changePasswordSchema`
    - Create `plate.ts` with `createPlateSchema`, `updatePlateSchema`
    - Create `auction.ts` with `createAuctionSchema`
    - Create `bid.ts` with `placeBidSchema`, `depositSchema`
    - Create `profile.ts` with `editProfileSchema`, `documentUploadSchema`
    - Create `index.ts` re-exporting all schemas
    - All schemas use Uzbek error messages matching design patterns
    - _Requirements: 1.1_

  - [x] 1.2 Integrate zod validation into Login and Register forms
    - Refactor `frontend/src/app/(auth)/login/page.tsx` to use `react-hook-form` with `zodResolver(loginSchema)`
    - Refactor `frontend/src/app/(auth)/register/page.tsx` to use `zodResolver(registerSchema)`
    - Display field-level error messages adjacent to invalid inputs
    - Disable submit button and show loading indicator while submission is in progress
    - Prevent API call when validation fails
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [x] 1.3 Integrate zod validation into Seller forms (plate creation, auction creation)
    - Refactor `frontend/src/app/(main)/seller/plates/create/page.tsx` with `zodResolver(createPlateSchema)`
    - Refactor `frontend/src/app/(main)/seller/auctions/create/page.tsx` with `zodResolver(createAuctionSchema)`
    - Display inline errors, prevent submission on validation failure
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [x] 1.4 Integrate zod validation into Profile, Password Change, and Document Upload forms
    - Refactor `frontend/src/app/(main)/profile/page.tsx` with `zodResolver(editProfileSchema)`
    - Add change password form with `zodResolver(changePasswordSchema)`
    - Refactor `frontend/src/app/(main)/profile/documents/page.tsx` with `zodResolver(documentUploadSchema)`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

  - [ ]* 1.5 Write unit tests for validation schemas
    - Test each schema with valid inputs returns success
    - Test each schema with invalid inputs returns appropriate error messages
    - Test cross-field refinements (password match, date range)
    - _Requirements: 1.1, 1.4_

- [x] 2. Frontend loading and error state components
  - [x] 2.1 Create reusable UI components under `frontend/src/components/ui/`
    - Create `Spinner.tsx` — animated spinner with size variants
    - Create `Skeleton.tsx` — skeleton loader with configurable shape/size
    - Create `ErrorMessage.tsx` — inline error with retry button
    - Create `ErrorBoundary.tsx` — class component catching unhandled errors with fallback UI and link to home
    - Create `LoadingButton.tsx` — button with disabled + spinner state during loading
    - _Requirements: 2.1, 2.2, 2.4, 2.5_

  - [x] 2.2 Integrate loading states into pages using React Query
    - Add skeleton loaders to auction list, auction detail, favorites, notifications, payments pages during data fetch
    - Add loading state to mutation buttons (bid placement, payment actions, profile save)
    - Prevent duplicate submissions by disabling buttons while mutation is pending
    - _Requirements: 2.1, 2.5_

  - [x] 2.3 Integrate error handling across the application
    - Configure React Query `defaultOptions` in `frontend/src/app/providers.tsx` to show toast notifications on API 4xx/5xx errors
    - Add `ErrorMessage` component with retry button for network failures on data pages
    - Wrap page content in `(main)/layout.tsx` with `ErrorBoundary`
    - _Requirements: 2.2, 2.3, 2.4_

  - [ ]* 2.4 Write unit tests for ErrorBoundary and LoadingButton
    - Test ErrorBoundary renders fallback when child throws
    - Test LoadingButton shows spinner and is disabled during loading
    - _Requirements: 2.4, 2.5_

- [x] 3. Frontend responsive design
  - [x] 3.1 Implement responsive Navbar with mobile hamburger menu
    - Refactor `frontend/src/components/layout/Navbar.tsx` to use `md:hidden` / `hidden md:flex` pattern
    - Add hamburger menu button (Menu/X icons from lucide-react)
    - Implement mobile dropdown navigation panel
    - _Requirements: 3.1, 3.2_

  - [x] 3.2 Apply responsive grid layouts across all pages
    - Convert auction list grid to `grid-cols-1 md:grid-cols-2 lg:grid-cols-3`
    - Convert seller plates grid to responsive columns
    - Stack forms to single column on mobile, side-by-side on desktop where appropriate
    - Replace fixed pixel values with rem/percentage/viewport units for layout containers
    - Hide non-essential sidebar elements below 1024px with collapsible sections
    - _Requirements: 3.1, 3.3, 3.4, 3.5_

- [x] 4. Missing frontend pages
  - [x] 4.1 Implement Home/Landing page at `frontend/src/app/page.tsx`
    - Hero section with registration CTA
    - Featured active auctions grid (fetched from backend `/api/v1/auctions?status=active`)
    - Platform statistics section (total auctions, users, completed sales)
    - How-it-works section explaining the auction process
    - _Requirements: 4.1, 4.3_

  - [x] 4.2 Create 404 Not Found page at `frontend/src/app/not-found.tsx`
    - Use Next.js `not-found.tsx` convention
    - Display user-friendly Uzbek message
    - Include navigation link back to home page
    - No client-side JS errors
    - _Requirements: 4.2, 4.4_

- [x] 5. Frontend page completeness
  - [x] 5.1 Complete auction list and detail pages
    - Auction list page with search, filters, pagination
    - Auction detail page with real-time bid display (WebSocket), bid form, countdown timer
    - _Requirements: 5.1_

  - [x] 5.2 Complete favorites and notifications pages
    - Favorites page with remove-from-favorites action
    - Notifications page grouped by read/unread with mark-as-read functionality
    - _Requirements: 5.1, 5.4_

  - [x] 5.3 Complete payments page
    - Payment history table with status indicators (pending, completed, failed)
    - Payment initiation action for won auctions
    - _Requirements: 5.1, 5.5_

  - [x] 5.4 Complete seller dashboard, plates, and auctions pages
    - Seller dashboard with summary stats
    - Seller plates page with create/view/manage plates including image upload
    - Seller auctions page with status management
    - _Requirements: 5.1, 5.3_

  - [x] 5.5 Complete admin panel pages (dashboard, users, auctions, payments)
    - Admin dashboard with overview metrics
    - Users page with data table, pagination, search, and action buttons
    - Auctions page with management controls
    - Payments page with data table and status filters
    - _Requirements: 5.1, 5.2_

- [x] 6. Checkpoint — Verify frontend builds and all pages render
  - Ensure `npm run build` completes without errors in the frontend directory
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Swagger API documentation setup
  - [x] 7.1 Add swaggo dependencies and general API annotations
    - Add `github.com/swaggo/swag`, `github.com/swaggo/gin-swagger`, `github.com/swaggo/files` to `go.mod`
    - Add general API info annotations to `vehicle_auction_system/cmd/server/main.go` (title, version, description, host, basePath, securityDefinitions)
    - Register `/swagger/*any` route with `ginSwagger.WrapHandler`
    - Import generated docs package in main
    - _Requirements: 6.1, 6.2, 6.4, 6.5_

  - [x] 7.2 Add swagger annotations to Auth and User handlers
    - Annotate all functions in `vehicle_auction_system/internal/auth/handler.go` (Register, Login, Refresh, Logout, GetProfile, ChangePassword)
    - Annotate all functions in `vehicle_auction_system/internal/user/handler.go` (GetProfile, UploadDocuments, SellerApplication, GetFavorites, AddFavorite, RemoveFavorite)
    - Include request body schemas, response schemas, tags, security requirements
    - _Requirements: 6.3, 7.1, 7.2_

  - [x] 7.3 Add swagger annotations to Plate and Auction handlers
    - Annotate all functions in `vehicle_auction_system/internal/plate/handler.go` (ListPlates, GetPlate, CreatePlate, UpdatePlate, DeletePlate, UploadImages, GetRegions)
    - Annotate all functions in `vehicle_auction_system/internal/auction/handler.go` (ListAuctions, GetAuction, CreateAuction, UpdateAuction, ScheduleAuction, StartAuction, CancelAuction, EndAuction)
    - _Requirements: 6.3, 7.3, 7.4_

  - [x] 7.4 Add swagger annotations to Bid, Payment, Notification, and Admin handlers
    - Annotate all functions in `vehicle_auction_system/internal/bid/handler.go` (PlaceBid, PlaceDeposit, GetMyBids, GetAuctionBids)
    - Annotate all functions in `vehicle_auction_system/internal/payment/handler.go` (CreatePayment, GetPayments, PaymentCallback)
    - Annotate all functions in `vehicle_auction_system/internal/notification/handler.go` (GetNotifications, MarkAsRead, GetUnreadCount)
    - Annotate all functions in `vehicle_auction_system/internal/admin/handler.go` (Dashboard, GetUsers, GetAuctions, GetPayments, GetAuditLogs, GetDocuments)
    - Document WebSocket endpoint `/ws/auction/:auction_id` with upgrade requirements
    - _Requirements: 6.3, 7.5, 7.6, 7.7, 7.8, 7.9_

  - [x] 7.5 Generate swagger docs and verify
    - Run `swag init -g cmd/server/main.go -o docs/` to generate `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`
    - Verify generated spec contains all documented endpoints
    - _Requirements: 6.1, 6.4_

- [x] 8. Checkpoint — Verify backend compiles and swagger generates
  - Ensure `go build ./...` succeeds in the backend directory
  - Ensure `swag init` produces valid output
  - Ensure all tests pass, ask the user if questions arise.

- [x] 9. Frontend Dockerfile and Next.js standalone config
  - [x] 9.1 Configure Next.js for standalone output
    - Modify `frontend/next.config.ts` to add `output: "standalone"`
    - _Requirements: 8.2_

  - [x] 9.2 Create frontend Dockerfile at `frontend/Dockerfile`
    - Multi-stage build: `node:20-alpine` builder stage, `node:20-alpine` runner stage
    - Builder: copy package files, `npm ci`, copy source, accept `NEXT_PUBLIC_API_URL` build arg, `npm run build`
    - Runner: set production env, create non-root user (nextjs:nodejs), copy standalone + static + public
    - Expose port 3000, run with `node server.js`
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

- [x] 10. Docker Compose full-stack orchestration
  - [x] 10.1 Create root-level `docker-compose.yml` at workspace root
    - Define services: nginx, backend, frontend, postgres, redis
    - Configure depends_on with health check conditions (backend → postgres+redis, frontend → backend, nginx → backend+frontend)
    - Define named volumes: `postgres_data`, `redis_data`, `uploads_data`
    - Define bridge network `auction-network` for all services
    - Expose only port 80 on nginx, keep internal ports unexposed to host
    - Set `restart: unless-stopped` on all services
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 11.5_

  - [x] 10.2 Configure health checks for all services in Docker Compose
    - PostgreSQL: `pg_isready -U auction_user -d vehicle_auction` with 5s interval
    - Redis: `redis-cli ping` with 5s interval
    - Backend: `wget --spider http://localhost:8080/health` with 10s interval
    - Frontend: `wget --spider http://localhost:3000` with 10s interval
    - _Requirements: 11.1, 11.2, 11.3, 11.4_

- [x] 11. Nginx reverse proxy configuration
  - [x] 11.1 Create `nginx/nginx.conf` at workspace root
    - Configure upstream blocks for backend (port 8080) and frontend (port 3000)
    - Route `/api/` → backend
    - Route `/ws/` → backend with WebSocket upgrade headers (Upgrade, Connection) and extended timeouts (86400s)
    - Route `/swagger/` → backend
    - Route `/uploads/` → backend
    - Route `/` (default) → frontend
    - Set proxy headers: Host, X-Real-IP, X-Forwarded-For, X-Forwarded-Proto
    - Set `client_max_body_size 20M`
    - Enable gzip compression
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7, 11.6_

- [x] 12. Final checkpoint — Full stack verification
  - Ensure `docker compose build` succeeds at the workspace root
  - Ensure all health checks are configured correctly
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- The project uses Go (backend) and TypeScript/Next.js (frontend)
- All UI text is in Uzbek language matching existing application patterns
- Property tests for zod schemas and nginx routing can be added in optional tasks
- The existing backend Dockerfile at `vehicle_auction_system/Dockerfile` is already present; this plan adds the frontend Dockerfile and root-level Docker Compose

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "2.1", "4.2", "7.1", "9.1"] },
    { "id": 1, "tasks": ["1.2", "1.3", "1.4", "3.1", "4.1", "7.2", "7.3", "9.2"] },
    { "id": 2, "tasks": ["1.5", "2.2", "2.3", "3.2", "5.1", "5.2", "5.3", "5.4", "5.5", "7.4"] },
    { "id": 3, "tasks": ["2.4", "7.5"] },
    { "id": 4, "tasks": ["10.1", "10.2", "11.1"] }
  ]
}
```
