# Requirements Document

## Introduction

This document specifies the requirements for making the Vehicle Auction System production-ready. The system is a Go (Gin) backend with a Next.js frontend that facilitates vehicle plate auctions. The current implementation contains critical gaps in payment integration, concurrency safety, verification flows, testing, and frontend completeness. This spec addresses all 18 identified deficiencies across critical, high, medium, and low severity levels to bring the system to production quality.

## Glossary

- **Auction_System**: The complete vehicle plate auction platform comprising the Backend_API and Frontend_App
- **Backend_API**: The Go/Gin HTTP server providing REST endpoints, WebSocket connections, and background scheduling
- **Frontend_App**: The Next.js web application providing the user interface
- **Bid_Service**: The backend service responsible for placing bids, managing deposits, and updating auction prices
- **Payment_Service**: The backend service responsible for processing payments through Payme and Click providers
- **Auth_Service**: The backend service handling user registration, login, token management, and verification
- **WebSocket_Hub**: The backend component managing real-time WebSocket connections and message broadcasting
- **Scheduler**: The background job runner that transitions auction states and checks payment deadlines
- **Payme**: An Uzbekistan payment provider with a JSON-RPC callback protocol
- **Click**: An Uzbekistan payment provider with a REST callback protocol
- **Deposit**: A required payment a bidder must make before participating in an auction
- **OTP**: One-Time Password sent via SMS or email for identity verification
- **Audit_Logger**: The service responsible for writing audit trail entries to the audit_logs table
- **Image_Processor**: The component responsible for resizing and optimizing uploaded images
- **Error_Boundary**: A React component that catches JavaScript errors in child component trees and displays a fallback UI

## Requirements

### Requirement 1: Atomic Bid Placement with Optimistic Locking

**User Story:** As a bidder, I want my bid to be processed atomically, so that concurrent bids do not corrupt the auction state.

#### Acceptance Criteria

1. WHEN a bid is placed, THE Bid_Service SHALL execute the bid creation, current price update, and winner assignment within a single database transaction, rolling back all changes if any step fails
2. WHEN two bids arrive concurrently for the same auction, THE Bid_Service SHALL use a SELECT FOR UPDATE lock on the auction row to serialize bid processing
3. IF the locked auction row shows the current price has changed since the bid was validated, THEN THE Bid_Service SHALL re-validate the bid amount against the new current price: IF the bid amount is still greater than or equal to the new current_price plus minimum_step, THEN THE Bid_Service SHALL proceed with the bid; IF the bid amount is less than the new current_price plus minimum_step, THEN THE Bid_Service SHALL roll back the transaction and return a 409 Conflict response with an error message indicating the price has changed
4. IF a bid transaction fails due to a database deadlock or lock wait timeout, THEN THE Bid_Service SHALL roll back the transaction and return a 503 Service Unavailable response with an error message indicating a temporary processing failure
5. THE Bid_Service SHALL complete a bid transaction within 500ms at the 95th percentile when the database connection pool utilization is below 80%

### Requirement 2: Payme Payment Provider Integration

**User Story:** As an auction winner, I want to pay via Payme, so that my payment is securely processed through a trusted local provider.

#### Acceptance Criteria

1. WHEN a Payme callback is received, THE Payment_Service SHALL verify the request signature using the configured Payme merchant key before processing any method
2. IF the Payme signature verification fails, THEN THE Payment_Service SHALL return a JSON-RPC error with code -32504 and reject the request without executing the requested method
3. WHEN a CheckPerformTransaction method is received with valid signature, THE Payment_Service SHALL validate that the referenced payment exists, has status PENDING, and the amount in the request params matches the payment record amount in tiyin; IF any validation fails, THEN THE Payment_Service SHALL return a JSON-RPC error response indicating the specific failure reason
4. WHEN a CreateTransaction method is received and CheckPerformTransaction validations pass, THE Payment_Service SHALL store the Payme transaction ID in the payment record, record the create_time, and transition the payment status from PENDING to a processing state
5. WHEN a PerformTransaction method is received and the transaction state is 1 (created), THE Payment_Service SHALL confirm the payment, update winner status to PAID, transition the auction status to PAID, and update the plate status to SOLD
6. WHEN a CancelTransaction method is received and the transaction state is 1 (created, not yet performed), THE Payment_Service SHALL transition the payment status back to PENDING, record the cancel reason from the request params, and send a notification of type PAYMENT to the user indicating that the payment was cancelled by the provider
7. IF a CancelTransaction method is received and the transaction state is 2 (already performed), THEN THE Payment_Service SHALL transition the payment status to REFUNDED, revert the winner status to WAITING_PAYMENT, revert the auction status from PAID to ENDED, and send a notification of type PAYMENT to the user indicating a refund
8. WHEN a CheckTransaction method is received, THE Payment_Service SHALL return the current transaction state, create_time, and perform_time (if payment has been performed) in the JSON-RPC response
9. THE Payment_Service SHALL log all Payme callback request and response data to the payment_transactions table, recording both request_data and response_data for each callback received
10. IF a CreateTransaction is received but the transaction has not been performed within 12 hours of create_time, THEN THE Payment_Service SHALL treat the transaction as expired and allow CancelTransaction to proceed

### Requirement 3: Click Payment Provider Integration

**User Story:** As an auction winner, I want to pay via Click, so that I can use my preferred payment method.

#### Acceptance Criteria

1. WHEN a Click callback is received, THE Payment_Service SHALL verify the sign_string using HMAC-MD5 with the configured Click secret key
2. IF the Click signature verification fails, THEN THE Payment_Service SHALL return error code -1 with an error note indicating a sign check failure, and SHALL NOT process the payment action
3. WHEN a Prepare action (action=0) is received with a valid signature, THE Payment_Service SHALL validate that a payment with the given merchant_trans_id exists and has status PENDING, and SHALL return the payment ID as merchant_prepare_id along with error code 0
4. IF a Prepare action is received and no payment with the given merchant_trans_id exists or the payment status is not PENDING, THEN THE Payment_Service SHALL return error code -5 with an error note indicating the payment was not found
5. IF a Prepare action is received and the callback amount does not match the stored payment amount, THEN THE Payment_Service SHALL return error code -2 with an error note indicating an incorrect amount
6. WHEN a Complete action (action=1) is received with error=0 in the request, THE Payment_Service SHALL mark the payment status as SUCCESS and record the click_trans_id as the provider_payment_id
7. IF the Complete action contains a non-zero error value, THEN THE Payment_Service SHALL mark the payment status as FAILED and record the error value from the request
8. THE Payment_Service SHALL persist all Click callback request data and corresponding response data to the payment_transactions table within 5 seconds of receiving the callback

### Requirement 4: Frontend Deposit Payment Flow

**User Story:** As a bidder, I want to pay the required deposit through the UI before bidding, so that I can participate in an auction.

#### Acceptance Criteria

1. WHEN an authenticated user views an active auction and has not paid a deposit, THE Frontend_App SHALL display a "Pay Deposit" button showing the deposit amount in the same currency format used for auction prices, positioned within the bid panel area
2. WHEN the user clicks "Pay Deposit", THE Frontend_App SHALL disable the button to prevent duplicate submissions, call the deposit endpoint, and display a loading indicator on the button until a response is received
3. WHEN the deposit payment succeeds, THE Frontend_App SHALL hide the deposit button, display a success toast notification for 5 seconds, and enable the bid input form without requiring a page reload
4. IF the deposit payment fails due to a server error or network timeout, THEN THE Frontend_App SHALL re-enable the "Pay Deposit" button and display an error toast notification containing the failure reason returned by the server
5. WHILE the user has not paid the deposit for the auction, THE Frontend_App SHALL disable the bid input and submit button and display a message explaining that a deposit payment is required before bidding
6. WHEN the auction detail page loads for an authenticated user, THE Frontend_App SHALL query the deposit status for that auction and render either the deposit payment UI or the bid form based on the response
7. WHEN the user has an active deposit for the auction, THE Frontend_App SHALL show a "Deposit Paid" badge and display the bid form with the input enabled

### Requirement 5: Email and Phone Verification with OTP

**User Story:** As a user, I want to verify my email and phone number, so that my account is trusted for bidding and payments.

#### Acceptance Criteria

1. WHEN an authenticated user requests email verification, THE Auth_Service SHALL invalidate any existing unexpired OTP for that email, generate a new 6-digit numeric OTP, store it in Redis with a 10-minute expiration, and send it to the user's registered email address
2. WHEN an authenticated user requests phone verification, THE Auth_Service SHALL invalidate any existing unexpired OTP for that phone number, generate a new 6-digit numeric OTP, store it in Redis with a 5-minute expiration, and send it via SMS to the user's registered phone number
3. WHEN a user submits an OTP for email verification that matches the stored OTP and has not expired, THE Auth_Service SHALL set the email_verified field to true and immediately invalidate the OTP so it cannot be reused
4. WHEN a user submits an OTP for phone verification that matches the stored OTP and has not expired, THE Auth_Service SHALL set the phone_verified field to true and immediately invalidate the OTP so it cannot be reused
5. IF an expired, non-matching, or already-used OTP is submitted, THEN THE Auth_Service SHALL return a 400 error with a message indicating the verification code is invalid or expired
6. IF a user submits 5 consecutive incorrect OTP attempts for a single verification request, THEN THE Auth_Service SHALL invalidate the current OTP and require the user to request a new one before retrying
7. THE Auth_Service SHALL rate-limit OTP generation requests to 3 per phone number per hour and 5 per email address per hour; IF a request exceeds this limit, THEN THE Auth_Service SHALL return a 429 response with an error message indicating the rate limit has been exceeded
8. IF a user requests verification for an email or phone number that is already verified, THEN THE Auth_Service SHALL return a 400 error with a message indicating the contact method is already verified
9. THE Frontend_App SHALL display verification status indicators on the profile page showing verified or unverified state for both email and phone, and provide input forms to request and submit OTPs for each verification type

### Requirement 6: Plate Image Display in Frontend

**User Story:** As a bidder, I want to see plate images in auction listings and details, so that I can evaluate what I am bidding on.

#### Acceptance Criteria

1. WHEN an auction detail page is loaded, THE Frontend_App SHALL fetch the plate data including associated images via the plate endpoint and display up to 10 images for that plate
2. WHEN plate images are available on the auction detail page, THE Frontend_App SHALL render them in a horizontally scrollable thumbnail strip below a primary display area, where the first image in the array is shown as the primary display and selecting any thumbnail replaces the primary display with that image
3. IF no plate images are available for a plate, THEN THE Frontend_App SHALL display a placeholder element containing the plate number text formatted as a rectangular badge with a border resembling a license plate outline
4. WHEN the auction card is displayed in a list view, THE Frontend_App SHALL show the first plate image as the card thumbnail, or the plate number placeholder defined in criterion 3 if no images exist
5. THE Frontend_App SHALL lazy-load plate images using a loading skeleton of the same dimensions as the image container while images are fetching, and each image element SHALL include an alt attribute containing the plate number
6. IF a plate image fails to load or the image fetch request fails, THEN THE Frontend_App SHALL display the plate number placeholder defined in criterion 3 in place of the failed image

### Requirement 7: Backend Test Suite

**User Story:** As a developer, I want comprehensive backend tests, so that I can verify correctness and prevent regressions.

#### Acceptance Criteria

1. THE Backend_API SHALL have unit tests for the Bid_Service covering: bid amount below minimum step (rejected), bid on inactive auction (rejected), bid without deposit (rejected), bid without approved passport (rejected), self-bidding prevention (rejected), valid bid placement (accepted with price update), and auction extension when bid is placed within the extension threshold
2. THE Backend_API SHALL have unit tests for the Payment_Service covering: Payme signature verification with valid key (accepted), Payme signature verification with invalid key (rejected with code -32504), Click HMAC-MD5 signature verification with valid key (accepted), Click signature verification with invalid key (rejected with error -1), and payment state transitions from PENDING to SUCCESS and PENDING to FAILED
3. THE Backend_API SHALL have unit tests for the Auth_Service covering: successful registration with unique email/phone, registration with duplicate email (rejected), login with valid credentials (tokens returned), login with invalid password (rejected), login with blocked account (rejected), token refresh with valid refresh token (new token pair issued), token refresh with expired token (rejected), and password change with correct old password (all refresh tokens invalidated)
4. THE Backend_API SHALL have integration tests for the bid placement endpoint that submit 10 concurrent bid requests for the same auction and verify that exactly one bid succeeds per price level and no data corruption occurs in the auction current_price or winner_id fields
5. THE Backend_API SHALL achieve a minimum of 70% line coverage as reported by `go test -coverprofile` across all packages under the internal/ directory
6. THE Backend_API SHALL include table-driven tests with boundary conditions including: bid amount equal to current_price + minimum_step (accepted), bid amount equal to current_price + minimum_step - 1 (rejected), bid placed at exactly auction end_time (rejected), bid placed 1 second before end_time within extension threshold (triggers extension), deposit amount of 0 (rejected), and auction start_time equal to current time (valid for scheduling)
7. THE Backend_API SHALL pass all unit and integration tests with zero failures when executed via `go test ./...` before any code is merged

### Requirement 8: Frontend Test Suite

**User Story:** As a developer, I want frontend tests, so that I can verify UI correctness and prevent regressions.

#### Acceptance Criteria

1. THE Frontend_App SHALL have unit tests for the authentication store covering: successful login (stores tokens in localStorage and sets user/isAuthenticated state), successful register (stores tokens and sets state), logout (removes tokens from localStorage and resets state to unauthenticated), and loadUser (fetches profile when token exists, clears state when token is absent or API call fails)
2. THE Frontend_App SHALL have component tests for the AuctionCard (renders auction status, current price, starting price, minimum step, bid count, and links to auction detail), the bid form section of the auction detail page (disables submit when bid amount is below minimum, calls the bid API on valid submission, and displays error feedback on failure), and the payments page (renders payment list with amount, status, and auction reference)
3. THE Frontend_App SHALL have tests for the useAuctionWebSocket hook covering: initial connection (sends auth message with token on open), reconnection (re-establishes connection within 5000 milliseconds after unexpected close when enabled is true), message handling (invokes onMessage callback with parsed event data for valid messages), and cleanup (closes connection and clears reconnect timeout on unmount)
4. THE Frontend_App SHALL have end-to-end tests for the critical user flow: login with valid credentials, navigate to auction listing, open an active auction detail, and place a bid with a valid amount that meets the minimum step requirement
5. THE Frontend_App SHALL achieve a minimum of 60% line coverage across all files in the src directory, as measured by the configured test framework's coverage reporter
6. IF no test framework is configured in the project, THEN THE Frontend_App SHALL include Vitest (for unit and component tests) and Playwright (for end-to-end tests) as devDependencies with corresponding test scripts defined in package.json

### Requirement 9: CORS Restriction for Production

**User Story:** As a system administrator, I want CORS to restrict origins in production, so that only authorized frontends can access the API.

#### Acceptance Criteria

1. WHILE the application environment is "production", THE Backend_API SHALL restrict CORS allowed origins to a configurable whitelist loaded from the CORS_ALLOWED_ORIGINS environment variable
2. WHILE the application environment is "development", THE Backend_API SHALL allow all origins for local development convenience by setting Access-Control-Allow-Origin to "*"
3. THE Backend_API SHALL parse the CORS_ALLOWED_ORIGINS value as a comma-separated list of origin URLs, trimming whitespace around each entry
4. IF a request origin is not in the allowed origins list in production mode, THEN THE Backend_API SHALL omit the Access-Control-Allow-Origin header, causing the browser to reject the response
5. IF the CORS_ALLOWED_ORIGINS environment variable is empty or not set in production mode, THEN THE Backend_API SHALL refuse to start and log an error indicating the missing CORS configuration

### Requirement 10: WebSocket Authentication via Query Parameter

**User Story:** As a bidder, I want WebSocket connections authenticated securely on connect, so that unauthorized users cannot receive real-time updates.

#### Acceptance Criteria

1. WHEN a WebSocket connection is initiated, THE Backend_API SHALL read the JWT token from the query parameter named "token" in the connection URL
2. WHEN the query parameter token has a valid signature, is not expired, and was issued by the system, THE Backend_API SHALL extract the user ID and role from the token claims and upgrade the HTTP connection to WebSocket
3. IF no token query parameter is provided, or the token is malformed, has an invalid signature, or is expired, THEN THE Backend_API SHALL reject the connection with an HTTP 401 response and SHALL NOT upgrade to WebSocket
4. THE Frontend_App SHALL append the current access token as a query parameter named "token" to the WebSocket URL when initiating the connection, rather than sending authentication as a post-connect message
5. WHEN a WebSocket connection is successfully authenticated, THE WebSocket_Hub SHALL associate the authenticated user ID from the token claims with the client connection and register the client to the room identified by the auction ID from the URL path
6. IF the access token expires while a WebSocket connection is active, THEN THE Backend_API SHALL close the connection with a WebSocket close frame, and THE Frontend_App SHALL reconnect using a current valid access token within 5 seconds

### Requirement 11: Audit Logging Service

**User Story:** As an administrator, I want all significant actions audit-logged, so that I can investigate issues and maintain compliance.

#### Acceptance Criteria

1. WHEN a bid is placed, THE Audit_Logger SHALL record the user_id, action "bid.placed", entity_type "bid", entity_id set to the bid identifier, and the bid amount in new_data
2. WHEN a payment status changes, THE Audit_Logger SHALL record the user_id, action "payment.status_changed", entity_type "payment", entity_id set to the payment identifier, old_data containing the previous status, and new_data containing the new status
3. WHEN an auction status transitions, THE Audit_Logger SHALL record the action "auction.status_changed", entity_type "auction", entity_id set to the auction identifier, old_data containing the previous status, new_data containing the new status, and user_id set to the acting user or null if triggered by the Scheduler
4. WHEN a user document is approved or rejected by an admin, THE Audit_Logger SHALL record the admin user_id, action "document.reviewed", entity_type "document", entity_id set to the document identifier, and new_data containing the decision ("approved" or "rejected")
5. THE Audit_Logger SHALL enqueue audit entries into a buffered channel and return control to the calling service within 5ms, so that request latency is not increased by audit logging
6. THE Audit_Logger SHALL store all entries in the existing audit_logs table using the indexes on entity_type, entity_id and created_at columns
7. IF the audit log buffer is full, THEN THE Audit_Logger SHALL drop the incoming entry and log a warning indicating audit entries are being lost due to backpressure
8. IF a database write for an audit entry fails, THEN THE Audit_Logger SHALL log the failure and discard the entry without retrying, ensuring the failure does not propagate to the originating service

### Requirement 12: Image Processing on Upload

**User Story:** As a seller, I want uploaded plate images automatically optimized, so that they load quickly for bidders.

#### Acceptance Criteria

1. WHEN an image is uploaded, THE Image_Processor SHALL generate a thumbnail version (200x200 pixels, cropped to center) and a display version (800x600 pixels, scaled to fit within bounds while preserving aspect ratio) in addition to storing the original
2. WHEN an image is uploaded, THE Image_Processor SHALL convert generated thumbnail and display versions to WebP format at a quality setting of 80% while preserving the original file in its uploaded format
3. IF an uploaded image exceeds 10MB or is not in JPEG, PNG, or WebP format, THEN THE Backend_API SHALL reject the upload with an error indicating the validation failure before processing
4. WHEN an image is uploaded, THE Image_Processor SHALL strip all EXIF metadata from the uploaded image and its generated versions before storing them
5. THE Backend_API SHALL return URLs for thumbnail, display, and original versions in the plate image response
6. IF image processing fails after the upload is accepted, THEN THE Backend_API SHALL retain the original image, mark the plate image record as processing failed, and return an error indicating the processing failure when the image versions are requested

### Requirement 13: Seller Application Flow in Frontend

**User Story:** As a buyer, I want to apply to become a seller through a clear UI flow, so that I can list my own plates for auction.

#### Acceptance Criteria

1. WHEN a buyer user views their profile, THE Frontend_App SHALL display a "Become a Seller" button if their role is "buyer" and no pending seller application exists for that user
2. WHEN the user submits a seller application, THE Frontend_App SHALL send the request to the backend and, upon a successful response, display a pending status indicator with a message confirming the application is under review
3. IF the seller application submission fails, THEN THE Frontend_App SHALL display an error message indicating the reason for failure and allow the user to retry submission
4. WHILE a seller application is pending review, THE Frontend_App SHALL show the application status as pending and disable the submission control to prevent resubmission
5. WHEN a seller application is approved and the user's profile data is refreshed, THE Frontend_App SHALL update the user's displayed role to "seller" and enable navigation to seller dashboard routes
6. IF a seller application is rejected, THEN THE Frontend_App SHALL display a rejection status indicator and allow the user to resubmit a new application
7. THE Frontend_App SHALL display the seller dashboard with navigation links for "My Plates" and "My Auctions" for users whose role is "seller" or "admin"

### Requirement 14: Environment-Based Configuration with Secrets Management

**User Story:** As a DevOps engineer, I want secrets loaded from environment variables, so that sensitive data is not committed to version control.

#### Acceptance Criteria

1. WHEN the environment variables DB_PASSWORD, JWT_ACCESS_SECRET, JWT_REFRESH_SECRET, REDIS_PASSWORD, PAYME_MERCHANT_KEY, or CLICK_SECRET_KEY are set to a non-empty string, THE Backend_API SHALL use those values instead of corresponding config.yaml values
2. IF an environment variable listed in criterion 1 is not set or is set to an empty string and the application environment is "development", THEN THE Backend_API SHALL fall back to the corresponding config.yaml value
3. WHILE the application environment is "production", THE Backend_API SHALL require DB_PASSWORD, JWT_ACCESS_SECRET, JWT_REFRESH_SECRET, REDIS_PASSWORD, PAYME_MERCHANT_KEY, CLICK_SECRET_KEY, and CORS_ALLOWED_ORIGINS to be set to non-empty strings via environment variables and SHALL terminate with a non-zero exit code within 5 seconds of startup if any are missing or empty, outputting an error message indicating which variable is missing without revealing other variable values
4. THE Backend_API SHALL support the following environment variables: DB_PASSWORD, JWT_ACCESS_SECRET, JWT_REFRESH_SECRET, REDIS_PASSWORD, PAYME_MERCHANT_KEY, CLICK_SECRET_KEY, CORS_ALLOWED_ORIGINS
5. WHEN the Backend_API falls back to a config.yaml secret value in development mode, THE Backend_API SHALL log a warning message at startup that names the variable being loaded from the config file without including the secret value in the log output
6. IF the application environment is not "development" and not "production", THEN THE Backend_API SHALL treat the environment as "production" and apply production secret requirements

### Requirement 15: Expired Refresh Token Cleanup

**User Story:** As a system administrator, I want expired refresh tokens cleaned up automatically, so that the database does not accumulate stale data.

#### Acceptance Criteria

1. THE Scheduler SHALL run a token cleanup job every 6 hours that deletes refresh tokens with expires_at earlier than the current server UTC time
2. WHEN the cleanup job runs, THE Auth_Service SHALL process deletions in batches of 1000 and continue processing subsequent batches until all expired tokens are deleted or a maximum of 100 batches (100,000 tokens) have been processed in a single run
3. WHEN the cleanup job completes, THE Auth_Service SHALL log the total number of expired tokens deleted in that run, including when zero tokens are deleted
4. IF a batch deletion fails during the cleanup job, THEN THE Scheduler SHALL stop processing further batches, log the failure including the number of tokens successfully deleted before the failure, and retry the full job on the next scheduled interval
5. WHEN the cleanup job reaches the maximum batch limit of 100 batches in a single run, THE Auth_Service SHALL log that the limit was reached and the remaining expired tokens will be processed on the next scheduled run

### Requirement 16: React Error Boundaries

**User Story:** As a user, I want to see a friendly error page instead of a white screen when something breaks, so that I can recover gracefully.

#### Acceptance Criteria

1. THE Frontend_App SHALL wrap each route group layout section ((main), (auth), and admin) in a dedicated Error_Boundary component that catches rendering errors thrown by its child component tree
2. WHEN an error is caught, THE Error_Boundary SHALL display a fallback UI in Uzbek containing an error heading, a brief message indicating that something went wrong, and a "Qayta urinish" (Retry) button
3. WHEN the "Qayta urinish" button is clicked, THE Error_Boundary SHALL reset its error state and attempt to re-render the child component tree
4. IF the same error occurs again after the retry attempt, THEN THE Error_Boundary SHALL continue displaying the fallback UI with the "Qayta urinish" button available
5. WHEN an error is caught, THE Error_Boundary SHALL log the error message and the React component stack trace to the browser console
6. THE Frontend_App SHALL have a global Error_Boundary at the application root level that catches any rendering error not caught by a lower-level Error_Boundary, displaying the same fallback UI structure as section-level boundaries

### Requirement 17: Mobile-Responsive Navigation

**User Story:** As a mobile user, I want a responsive navigation menu, so that I can navigate the application on any screen size.

#### Acceptance Criteria

1. WHILE the viewport width is below 768px, THE Frontend_App SHALL hide the desktop navigation links and display a hamburger menu button with an accessible label
2. WHEN the hamburger button is tapped, THE Frontend_App SHALL display a slide-in navigation panel from the left side containing all navigation links available to the user's current role (e.g., auction links, seller dashboard link for sellers, admin link for admins) within 300ms
3. WHEN a navigation link is selected in the mobile panel, THE Frontend_App SHALL close the panel and navigate to the selected page
4. WHILE the mobile navigation panel is open, THE Frontend_App SHALL display the user avatar (or default user icon if no avatar is set) and authentication actions (login/logout) within the panel
5. WHILE the mobile menu is open, THE Frontend_App SHALL prevent background page scrolling and trap keyboard focus within the panel
6. IF the user taps outside the mobile navigation panel or presses the Escape key, THEN THE Frontend_App SHALL close the panel
7. WHILE the viewport width is at or above 768px, IF the mobile navigation panel is open, THEN THE Frontend_App SHALL close the panel and restore the full desktop navigation bar

### Requirement 18: Auction Search and Filter UI

**User Story:** As a bidder, I want to search and filter auctions by region, price range, and text, so that I can find relevant plates.

#### Acceptance Criteria

1. THE Frontend_App SHALL display a filter bar on the auctions list page with a region dropdown populated from the regions API, minimum price numeric input, maximum price numeric input, and a text search input that accepts between 1 and 100 characters
2. WHEN filter values are changed, THE Frontend_App SHALL debounce input for 300ms before issuing the API call and then update the displayed auction list with the results
3. WHEN a region filter is selected, THE Frontend_App SHALL pass the region code parameter to the backend and display only auctions for plates in that region
4. WHEN price range values are set, THE Frontend_App SHALL validate that min_price is less than or equal to max_price and that both values are non-negative before passing min_price and max_price to the backend API
5. IF the min_price value exceeds the max_price value, THEN THE Frontend_App SHALL display a validation error message indicating the invalid range and SHALL NOT issue the API call
6. WHEN a text search query of at least 2 characters is entered, THE Frontend_App SHALL pass the search term to the backend to filter against plate numbers and descriptions
7. THE Frontend_App SHALL persist active filter selections in URL query parameters using keys region, min_price, max_price, and search so that filtered views are shareable and bookmarkable
8. WHEN filters return no matching auctions, THE Frontend_App SHALL display an empty state message indicating no auctions match the current filters
9. WHEN a filter is cleared or reset to its default value, THE Frontend_App SHALL remove the corresponding query parameter from the URL and re-fetch the unfiltered auction list

### Requirement 19: Graceful WebSocket Shutdown

**User Story:** As a system administrator, I want WebSocket connections closed gracefully during server shutdown, so that clients receive a proper disconnect and can reconnect to a new instance.

#### Acceptance Criteria

1. WHEN the server receives a SIGTERM or SIGINT signal, THE WebSocket_Hub SHALL send a close frame with code 1001 (Going Away) to all connected clients before the server stops accepting new connections
2. WHILE the server is in shutdown state, THE Backend_API SHALL wait up to 5 seconds for all WebSocket connections to complete their close handshake before proceeding with process termination
3. IF a WebSocket client does not respond to the close frame within 5 seconds, THEN THE Backend_API SHALL forcefully close the TCP connection for that client
4. WHEN a client receives a 1001 close code, THE Frontend_App SHALL attempt to reconnect after a 2-second delay instead of the standard 5-second delay, for a maximum of 5 reconnection attempts
5. IF a WebSocket message is in-flight from a client at the moment of shutdown signal receipt, THEN THE WebSocket_Hub SHALL process and acknowledge messages already received before sending the close frame
6. IF the Frontend_App fails to reconnect after 5 attempts following a 1001 close code, THEN THE Frontend_App SHALL display a connection lost indicator and stop further automatic reconnection attempts
