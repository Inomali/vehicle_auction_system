# Requirements Document

## Introduction

This document defines the comprehensive business logic and system rules for the Vehicle Plate Auction System. The system enables sellers to list vehicle plates for auction, buyers to bid on plates in real-time, and administrators to manage the platform. Key areas include role-based access control (ADMIN, SELLER, BUYER), a complete auction lifecycle with state transitions, bid validation with anti-sniping protection, winner selection with fallback logic, payment processing with deadlines, real-time notifications via WebSocket, Redis caching, background job scheduling, and security enforcement including rate limiting.

## Glossary

- **Auction_System**: The Vehicle Plate Auction System backend application built with Go/Gin
- **Bid_Service**: The service responsible for validating and processing bid placements
- **Auction_Service**: The service responsible for managing auction lifecycle and state transitions
- **Payment_Service**: The service responsible for processing winner payments and deadline enforcement
- **Notification_Service**: The service responsible for creating and delivering user notifications
- **Scheduler**: The background job system that runs periodic tasks via cron-like tickers
- **Cache_Layer**: The Redis-based caching layer for auction data
- **WebSocket_Hub**: The real-time communication hub that broadcasts auction events to subscribed clients
- **Auth_Middleware**: The middleware responsible for JWT validation and role-based access enforcement
- **Rate_Limiter**: The middleware responsible for enforcing request rate limits per endpoint
- **Anti_Sniping_Guard**: The logic that extends auction end time when late bids are placed
- **Winner_Selector**: The logic that determines the auction winner based on highest bid amount
- **BUYER**: A registered user with an approved passport who can place bids and make payments
- **SELLER**: A registered user approved by an admin who can create plates and auctions
- **ADMIN**: A platform administrator who can manage users, auctions, payments, and reports
- **Passport_Verification**: The process of admin-approving a user's uploaded passport document
- **Payment_Deadline**: The 24-hour window a winner has to complete payment after winning

## Requirements

### Requirement 1: Role-Based Access Control

**User Story:** As a platform operator, I want the system to enforce role-based access control with three distinct roles (ADMIN, SELLER, BUYER), so that each user type can only perform authorized actions.

#### Acceptance Criteria

1. THE Auth_Middleware SHALL recognize exactly three user roles: ADMIN, SELLER, and BUYER, and reject any request bearing a token with an unrecognized role value by returning a 403 Forbidden response
2. WHEN a user with role BUYER accesses a SELLER-only or ADMIN-only endpoint, THE Auth_Middleware SHALL return a 403 Forbidden response with an error message indicating insufficient permissions
3. WHEN a user with role SELLER accesses an ADMIN-only endpoint, THE Auth_Middleware SHALL return a 403 Forbidden response with an error message indicating insufficient permissions
4. WHEN a user with role BUYER accesses auction list, auction detail, bid history, own notifications, or own payments endpoints, THE Auth_Middleware SHALL permit the request
5. WHEN a user with role SELLER accesses own plates, own auctions, or statistics endpoints, THE Auth_Middleware SHALL permit the request
6. WHEN a user with role SELLER accesses BUYER-permitted endpoints (auction list, auction detail, bid history, own notifications, own payments), THE Auth_Middleware SHALL permit the request
7. WHEN a user with role ADMIN accesses user management, plate management, auction management, payment management, or report endpoints, THE Auth_Middleware SHALL permit the request
8. WHEN a new user registers, THE Auction_System SHALL assign the BUYER role by default
9. WHEN an ADMIN approves a seller application, THE Auction_System SHALL change the user role from BUYER to SELLER
10. IF a request lacks an Authorization header or contains an invalid or expired token, THEN THE Auth_Middleware SHALL return a 401 Unauthorized response before any role check is performed
11. IF an ADMIN attempts to approve a seller application for a user whose role is already SELLER or ADMIN, THEN THE Auction_System SHALL reject the request and return an error message indicating the user is not eligible for role change

### Requirement 2: Auction Lifecycle State Machine

**User Story:** As a platform operator, I want auctions to follow a strict state machine (DRAFT → SCHEDULED → ACTIVE → ENDED → PAID), so that auction progression is predictable and auditable.

#### Acceptance Criteria

1. WHEN a SELLER creates an auction with a plate, starting price, minimum step, and start/end time, THE Auction_Service SHALL create the auction with status DRAFT, where start_time is at least 1 hour in the future and end_time is at least 1 hour after start_time
2. WHEN a SELLER submits a DRAFT auction for scheduling, THE Auction_Service SHALL validate that start_time is still in the future and transition the auction status to SCHEDULED
3. WHILE an auction has status SCHEDULED and the current time is at or past the auction start_time, THE Scheduler SHALL transition the auction status to ACTIVE within 60 seconds of the start_time being reached
4. WHILE an auction has status ACTIVE and the current time is at or past the auction end_time, THE Scheduler SHALL transition the auction status to ENDED within 60 seconds of the end_time being reached
5. WHEN a winner completes payment for an ENDED auction, THE Payment_Service SHALL transition the auction status to PAID and record the payment timestamp
6. WHEN a SELLER cancels an auction with status DRAFT or SCHEDULED, THE Auction_Service SHALL transition the auction status to CANCELLED
7. WHEN an ADMIN cancels an auction with status ACTIVE, THE Auction_Service SHALL transition the auction status to CANCELLED
8. IF a state transition is requested that does not follow the allowed transitions (DRAFT→SCHEDULED, SCHEDULED→ACTIVE, ACTIVE→ENDED, ENDED→PAID, DRAFT→CANCELLED, SCHEDULED→CANCELLED, ACTIVE→CANCELLED), THEN THE Auction_Service SHALL reject the transition and return an error indicating the current status and the disallowed target status
9. WHEN an auction transitions to CANCELLED from ACTIVE status, THE Auction_Service SHALL release all bid deposits for that auction within 5 minutes of the cancellation
10. IF a winner does not complete payment within 24 hours of the auction transitioning to ENDED, THEN THE Auction_Service SHALL keep the auction in ENDED status and mark the winner record as EXPIRED
11. WHEN any auction status transition occurs, THE Auction_Service SHALL record the previous status, new status, timestamp, and the actor who initiated the transition for audit purposes

### Requirement 3: Auction Start Scheduling

**User Story:** As a platform operator, I want scheduled auctions to start automatically at their designated time, so that auctions begin without manual intervention.

#### Acceptance Criteria

1. THE Scheduler SHALL execute the auction start job every 60 seconds
2. WHEN the auction start job executes, THE Scheduler SHALL query all auctions WHERE status equals SCHEDULED AND start_time is at or before the current time
3. WHEN the Scheduler finds auctions matching the start criteria, THE Scheduler SHALL transition each matching auction status from SCHEDULED to ACTIVE
4. IF the Scheduler fails to transition an individual auction, THEN THE Scheduler SHALL log the error and continue processing remaining auctions

### Requirement 4: Bid Placement Validation

**User Story:** As a buyer, I want the system to validate my bids against all business rules, so that only legitimate bids are accepted.

#### Acceptance Criteria

1. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the user is authenticated via a valid access token
2. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the user has an approved passport (document status equals APPROVED)
3. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the auction status is ACTIVE
4. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the current server time is before the auction end_time
5. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the bid amount is greater than or equal to current_price plus minimum_step
6. WHEN a BUYER places a bid, THE Bid_Service SHALL verify the user has paid the bid deposit for that auction
7. WHEN a BUYER places a bid on an auction where the BUYER is the last bidder, THE Bid_Service SHALL reject the bid with an error indicating self-bidding is not allowed
8. IF any bid validation fails, THEN THE Bid_Service SHALL return an error message identifying the specific validation rule that failed, without exposing internal system details
9. WHEN a valid bid is placed, THE Bid_Service SHALL update the auction current_price to the bid amount and set the winner_id to the bidding user
10. IF the auction_id provided in the bid request does not match any existing auction, THEN THE Bid_Service SHALL return an error indicating the auction was not found
11. WHEN a valid bid is placed and the remaining time until auction end_time is less than or equal to the configured extension threshold, THE Bid_Service SHALL extend the auction end_time by the configured extension duration

### Requirement 5: Anti-Sniping Protection

**User Story:** As a platform operator, I want the auction to extend when bids are placed near the end time, so that all buyers have a fair chance to respond to last-moment bids.

#### Acceptance Criteria

1. WHEN a valid bid is placed within the last 2 minutes before the auction end_time, THE Anti_Sniping_Guard SHALL extend the auction end_time by 2 minutes from the current end_time
2. WHEN the Anti_Sniping_Guard extends an auction, THE WebSocket_Hub SHALL broadcast an AUCTION_EXTENDED event to all clients subscribed to that auction room
3. WHEN a valid bid is placed more than 2 minutes before the auction end_time, THE Anti_Sniping_Guard SHALL not modify the auction end_time

### Requirement 6: Winner Selection

**User Story:** As a platform operator, I want the system to automatically select the highest bidder as the winner when an auction ends, so that winners are determined fairly and immediately.

#### Acceptance Criteria

1. WHEN the Scheduler detects an ACTIVE auction whose end_time has passed, THE Winner_Selector SHALL identify the bid with the maximum amount for that auction
2. WHEN a winner is identified, THE Winner_Selector SHALL create an auction_winners record with the winner user_id, winning_amount, payment_deadline set to 24 hours from creation, and status WAITING_PAYMENT
3. WHEN a winner is identified, THE Notification_Service SHALL send a notification to the winner with the message "Congratulations! You won auction"
4. WHEN an auction ends with zero bids, THE Auction_Service SHALL transition the auction to ENDED status without creating a winner record
5. THE Scheduler SHALL execute the auction finish job every 30 seconds

### Requirement 7: Payment Processing and Deadline

**User Story:** As a winner, I want a 24-hour window to complete payment, so that I have adequate time to arrange funds after winning.

#### Acceptance Criteria

1. WHEN a winner initiates payment within the 24-hour deadline, THE Payment_Service SHALL create a payment record with status PENDING, the winning_amount, and the selected provider (one of PAYME, CLICK, or UZUM)
2. IF a winner initiates payment after the 24-hour deadline has passed or the winner status is not WAITING_PAYMENT, THEN THE Payment_Service SHALL reject the request with an error message indicating the payment window has expired or payment is already processed
3. WHEN a payment provider confirms successful payment, THE Payment_Service SHALL update the payment record status to SUCCESS and update the winner status from WAITING_PAYMENT to PAID
4. WHEN a payment is confirmed, THE Payment_Service SHALL transition the auction status from ENDED to PAID
5. WHEN a payment is confirmed, THE Payment_Service SHALL update the plate status from AUCTION to SOLD
6. WHEN a payment is confirmed, THE Notification_Service SHALL send a notification of type PAYMENT to the winner indicating that payment has been received
7. THE Scheduler SHALL execute the payment deadline check job every 5 minutes
8. WHEN the payment deadline check finds a winner record with status WAITING_PAYMENT and payment_deadline before the current time, THE Payment_Service SHALL update the winner status to EXPIRED
9. WHEN the payment deadline check expires a winner record, THE Notification_Service SHALL send a notification of type PAYMENT to the winner indicating that the payment deadline has passed and the auction win has been forfeited

### Requirement 8: Second Winner Fallback

**User Story:** As a platform operator, I want the system to offer the auction to the next highest bidder when the first winner fails to pay, so that auctions still result in a sale.

#### Acceptance Criteria

1. WHEN a winner record status transitions to EXPIRED, THE Winner_Selector SHALL identify the next highest bid that is lower than the expired winner's winning_amount, placed by a different user, and not associated with any existing auction_winners record for the same auction; IF multiple eligible bids share the same amount, THEN THE Winner_Selector SHALL select the bid with the earliest created_at timestamp
2. WHEN a second winner is identified, THE Winner_Selector SHALL create a new auction_winners record with the second winner's user_id, their bid amount as winning_amount, a new payment_deadline set to 24 hours from the time of record creation, and status WAITING_PAYMENT
3. WHEN a second winner is identified, THE Notification_Service SHALL send a notification of type WINNER to the second winner with the message "Congratulations! You won auction"
4. IF no eligible second winner exists (no other bids from different users below the expired winner's winning_amount), THEN THE Auction_Service SHALL keep the auction in ENDED status without creating a new winner record
5. THE Winner_Selector SHALL apply the fallback process at most 1 time per auction; IF the second winner's record also transitions to EXPIRED, THEN THE Auction_Service SHALL keep the auction in ENDED status without selecting a third winner

### Requirement 9: Real-Time WebSocket Events

**User Story:** As a buyer watching an auction, I want to receive real-time updates about new bids and auction completion, so that I can react immediately to auction activity.

#### Acceptance Criteria

1. WHEN a client subscribes to a WebSocket connection with room auction:{auction_id}, THE WebSocket_Hub SHALL add the client to the specified auction room
2. WHEN a valid bid is placed, THE WebSocket_Hub SHALL broadcast a NEW_BID event containing the current_price and bidder information to all clients in the auction room
3. WHEN an auction transitions to ENDED status, THE WebSocket_Hub SHALL broadcast an AUCTION_ENDED event containing the winner information to all clients in the auction room
4. WHEN the Anti_Sniping_Guard extends an auction, THE WebSocket_Hub SHALL broadcast an AUCTION_EXTENDED event containing the new end_time to all clients in the auction room

### Requirement 10: Redis Caching Strategy

**User Story:** As a platform operator, I want frequently accessed auction data cached in Redis, so that the system can handle high read traffic without overloading the database.

#### Acceptance Criteria

1. WHEN a client requests the auction list, THE Cache_Layer SHALL serve the response from Redis cache if a valid cache entry exists with TTL of 30 seconds
2. WHEN a client requests auction detail, THE Cache_Layer SHALL serve the response from Redis cache if a valid cache entry exists with TTL of 10 seconds
3. WHEN a client requests top auctions, THE Cache_Layer SHALL serve the response from Redis cache if a valid cache entry exists with TTL of 5 minutes
4. WHEN a bid is placed on an auction, THE Cache_Layer SHALL invalidate the cached auction detail for that auction
5. IF Redis is unavailable, THEN THE Cache_Layer SHALL fall back to direct database queries and log a warning

### Requirement 11: Notification Event Triggers

**User Story:** As a user, I want to receive notifications for important auction events, so that I stay informed about auctions I participate in.

#### Acceptance Criteria

1. WHEN a new bid is placed on an auction, THE Notification_Service SHALL send a notification to the previous highest bidder with the message "Someone outbid you"
2. WHEN an auction ends and a winner is selected, THE Notification_Service SHALL send a notification to the winner with the message "Congratulations! You won auction"
3. WHEN a payment is confirmed, THE Notification_Service SHALL send a notification to the payer with the message "Payment received"
4. WHEN an auction transitions to ENDED status, THE Notification_Service SHALL send a notification to all participants of that auction with the message "Auction completed"
5. THE Scheduler SHALL execute the notification sending job every 60 seconds to process queued notifications

### Requirement 12: Background Job Scheduling

**User Story:** As a platform operator, I want background jobs to run at defined intervals, so that time-sensitive operations execute reliably without manual intervention.

#### Acceptance Criteria

1. THE Scheduler SHALL run the auction start job (SCHEDULED → ACTIVE transitions) every 60 seconds
2. THE Scheduler SHALL run the auction finish job (ACTIVE → ENDED transitions and winner selection) every 30 seconds
3. THE Scheduler SHALL run the payment deadline check job (WAITING_PAYMENT expiration) every 300 seconds
4. THE Scheduler SHALL run the notification sending job every 60 seconds
5. IF a background job encounters an error during execution, THEN THE Scheduler SHALL log the error with context and continue to the next scheduled execution
6. WHEN the Auction_System starts, THE Scheduler SHALL initialize and start all background jobs

### Requirement 13: Security - Authentication and Token Management

**User Story:** As a platform operator, I want secure authentication with short-lived access tokens and longer refresh tokens, so that user sessions are protected against token theft.

#### Acceptance Criteria

1. WHEN a user logs in with valid credentials, THE Auction_System SHALL issue a JWT access token with a 15-minute expiry and a refresh token with a 7-day expiry
2. WHEN a user provides an expired access token, THE Auth_Middleware SHALL return a 401 Unauthorized response with an indication that the token is expired
3. WHEN a user provides a valid refresh token, THE Auction_System SHALL issue a new access token with a 15-minute expiry
4. THE Auction_System SHALL hash all user passwords using bcrypt before storing them in the database
5. IF a user provides an invalid or tampered token, THEN THE Auth_Middleware SHALL return a 401 Unauthorized response

### Requirement 14: Security - Rate Limiting

**User Story:** As a platform operator, I want rate limiting on sensitive endpoints, so that the system is protected against brute-force attacks and bid flooding.

#### Acceptance Criteria

1. THE Rate_Limiter SHALL limit login endpoint requests to 5 requests per 60-second fixed window per IP address, counting all attempts regardless of login success or failure
2. THE Rate_Limiter SHALL limit bid placement endpoint requests to 20 requests per 60-second fixed window per authenticated user
3. WHEN a client exceeds the rate limit, THE Rate_Limiter SHALL reject the request without executing the endpoint handler and return a 429 Too Many Requests response with a Retry-After header indicating the number of seconds remaining until the current window resets
4. THE Rate_Limiter SHALL use Redis to store rate limit counters with automatic key expiration matching the 60-second window duration
5. IF Redis is unavailable, THEN THE Rate_Limiter SHALL allow the request to proceed to the endpoint handler and log an error indicating the rate limiter could not enforce the limit
6. THE Rate_Limiter SHALL limit registration endpoint requests to 3 requests per 60-second fixed window per IP address

### Requirement 15: Seller Auction Management

**User Story:** As a seller, I want to create plates and manage my auctions, so that I can list my vehicle plates for sale.

#### Acceptance Criteria

1. WHEN a SELLER creates a plate, THE Auction_System SHALL store the plate with the seller's user_id as created_by and status AVAILABLE
2. WHEN a SELLER creates an auction for a plate, THE Auction_System SHALL verify the plate belongs to the seller (created_by matches the seller user_id)
3. WHEN a SELLER creates an auction for a plate, THE Auction_System SHALL verify the plate status is AVAILABLE
4. WHEN a SELLER cancels an auction with status DRAFT or SCHEDULED, THE Auction_Service SHALL transition the auction to CANCELLED and set the plate status back to AVAILABLE
5. WHEN a SELLER attempts to cancel an auction with status ACTIVE, THE Auction_Service SHALL reject the cancellation with an error (only ADMIN can cancel active auctions)
6. WHEN an auction is created for a plate, THE Auction_System SHALL update the plate status from AVAILABLE to AUCTION

### Requirement 16: Admin Emergency Controls

**User Story:** As an admin, I want emergency controls to manage auctions and users, so that I can intervene when issues arise on the platform.

#### Acceptance Criteria

1. WHEN an ADMIN blocks a user, THE Auction_System SHALL set the user status to blocked and invalidate all active refresh tokens for that user
2. WHEN an ADMIN cancels an ACTIVE auction, THE Auction_Service SHALL transition the auction to CANCELLED, release all bid deposits, and set the plate status back to AVAILABLE
3. WHEN an ADMIN manually selects a winner for an ENDED auction, THE Winner_Selector SHALL create an auction_winners record with the specified user_id and the user's bid amount
4. WHEN an ADMIN approves a user's passport document, THE Auction_System SHALL update the document status to APPROVED
5. WHEN an ADMIN approves a seller application, THE Auction_System SHALL update the user role to SELLER
6. WHILE a user has status blocked, THE Auth_Middleware SHALL reject all authentication attempts for that user with a 403 Forbidden response

### Requirement 17: Buyer Passport Verification Prerequisite

**User Story:** As a platform operator, I want buyers to have an approved passport before participating in auctions, so that all bidders are verified individuals.

#### Acceptance Criteria

1. WHEN a BUYER submits passport documents (series, number, PINFL, front image, back image), THE Auction_System SHALL create a user_documents record with status PENDING
2. WHILE a BUYER does not have a user_documents record with status APPROVED, THE Bid_Service SHALL reject any bid placement attempt with an error indicating passport verification is required
3. WHILE a BUYER does not have a user_documents record with status APPROVED, THE Bid_Service SHALL reject any deposit payment attempt with an error indicating passport verification is required
4. WHEN an ADMIN approves a passport document, THE Auction_System SHALL update the document status from PENDING to APPROVED

### Requirement 18: Outbid Notification to Previous Bidder

**User Story:** As a buyer who has been outbid, I want to be notified immediately, so that I can decide whether to place a higher bid.

#### Acceptance Criteria

1. WHEN a valid bid is placed and a previous highest bidder exists, THE Notification_Service SHALL create a notification for the previous highest bidder with type "outbid" and message "Someone outbid you"
2. WHEN a valid bid is placed and no previous bid exists for the auction, THE Notification_Service SHALL not create an outbid notification
