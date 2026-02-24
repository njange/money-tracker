# Money Tracker API

A backend-only RESTful API for tracking personal finances across multiple wallets. Built with Go and PostgreSQL, emphasizing correctness, data integrity, and clean architecture.

## 📚 API Documentation

**Interactive Swagger UI available at:** [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

The Swagger documentation provides:
- Complete API reference with all endpoints
- Request/response examples
- Model schemas
- Interactive testing interface
- Try-it-out functionality

## Core Principles

- **No stored balances**: All balances are computed in real-time from transactions via SQL aggregation
- **Immutable transactions**: Once created, transactions cannot be modified or deleted
- **Database-enforced constraints**: Business rules are enforced at both application and database levels
- **Decimal precision**: Uses `shopspring/decimal` library for accurate money calculations (no floats)
- **Clean architecture**: Clear separation between HTTP, business logic, and data access layers

## Technology Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL 14+
- **Database Driver**: `lib/pq`
- **UUID Generation**: `google/uuid`
- **Decimal Handling**: `shopspring/decimal`

## Database Schema

### Users
```sql
- id (UUID, PK)
- name (VARCHAR, NOT NULL)
- email (VARCHAR, UNIQUE, OPTIONAL)
- created_at (TIMESTAMP)
```

### Wallets
```sql
- id (UUID, PK)
- user_id (UUID, FK → users)
- name (VARCHAR, NOT NULL)
- currency (VARCHAR, DEFAULT 'KES')
- created_at (TIMESTAMP)
- UNIQUE(user_id, name)
```

### Transactions
```sql
- id (UUID, PK)
- wallet_id (UUID, FK → wallets)
- type (ENUM: 'income' | 'expense')
- amount (NUMERIC, CHECK > 0)
- description (TEXT, OPTIONAL)
- created_at (TIMESTAMP)
```

## API Endpoints

### Users

#### Create User
```http
POST /users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"  // optional
}

Response: 201 Created
{
  "id": "uuid",
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2026-02-24T09:00:00Z"
}
```

#### Get User Profile
```http
GET /users/{id}

Response: 200 OK
{
  "id": "uuid",
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2026-02-24T09:00:00Z",
  "wallets": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "name": "Savings",
      "currency": "KES",
      "created_at": "2026-02-24T09:00:00Z",
      "balance": "15000.0000"
    }
  ],
  "overall_balance": "15000.0000"
}
```

### Wallets

#### Create Wallet
```http
POST /wallets
Content-Type: application/json

{
  "user_id": "uuid",
  "name": "Savings",
  "currency": "KES"  // optional, defaults to KES
}

Response: 201 Created
{
  "id": "uuid",
  "user_id": "uuid",
  "name": "Savings",
  "currency": "KES",
  "created_at": "2026-02-24T09:00:00Z"
}
```

#### Get Wallet Details
```http
GET /wallets/{id}

Response: 200 OK
{
  "id": "uuid",
  "user_id": "uuid",
  "name": "Savings",
  "currency": "KES",
  "created_at": "2026-02-24T09:00:00Z",
  "balance": "15000.0000",
  "transactions": [
    {
      "id": "uuid",
      "wallet_id": "uuid",
      "type": "income",
      "amount": "20000.0000",
      "description": "Salary",
      "created_at": "2026-02-24T09:00:00Z"
    },
    {
      "id": "uuid",
      "wallet_id": "uuid",
      "type": "expense",
      "amount": "5000.0000",
      "description": "Rent",
      "created_at": "2026-02-24T10:00:00Z"
    }
  ]
}
```

### Transactions

#### Create Transaction
```http
POST /transactions
Content-Type: application/json

{
  "wallet_id": "uuid",
  "type": "income",  // or "expense"
  "amount": "20000.50",
  "description": "Monthly salary"  // optional
}

Response: 201 Created
{
  "id": "uuid",
  "wallet_id": "uuid",
  "type": "income",
  "amount": "20000.5000",
  "description": "Monthly salary",
  "created_at": "2026-02-24T09:00:00Z"
}
```

### Health Check
```http
GET /health

Response: 200 OK
OK
```

## Setup Instructions

### Prerequisites

- Go 1.21 or later
- PostgreSQL 14 or later
- Git

### Installation

1. **Clone the repository**
   ```bash
   cd Backend/money-tracker
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL database**
   ```bash
   # Create database
   createdb money_tracker

   # Run migrations
   psql -d money_tracker -f migrations/001_create_users_table.up.sql
   psql -d money_tracker -f migrations/002_create_wallets_table.up.sql
   psql -d money_tracker -f migrations/003_create_transactions_table.up.sql
   ```

4. **Configure environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

5. **Build and run**
   ```bash
   go build -o money-tracker
   ./money-tracker
   ```

   Or run directly:
   ```bash
   go run main.go
   ```

6. **Generate Swagger documentation** (if you make changes to API annotations)
   ```bash
   go run github.com/swaggo/swag/cmd/swag@latest init --parseDependency --parseInternal
   ```

The server will start on `http://localhost:8080`

**Access Swagger UI:** Navigate to [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) to view interactive API documentation.

### Running Migrations

To apply migrations:
```bash
psql -d money_tracker -f migrations/001_create_users_table.up.sql
psql -d money_tracker -f migrations/002_create_wallets_table.up.sql
psql -d money_tracker -f migrations/003_create_transactions_table.up.sql
```

To rollback migrations (in reverse order):
```bash
psql -d money_tracker -f migrations/003_create_transactions_table.down.sql
psql -d money_tracker -f migrations/002_create_wallets_table.down.sql
psql -d money_tracker -f migrations/001_create_users_table.down.sql
```

## Configuration

Configuration is done via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | PostgreSQL username | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | `postgres` |
| `DB_NAME` | Database name | `money_tracker` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `SERVER_PORT` | HTTP server port | `8080` |

## Project Structure

```
money-tracker/
├── docs/                    # Generated Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── migrations/              # SQL migration files
│   ├── 001_create_users_table.up.sql
│   ├── 001_create_users_table.down.sql
│   ├── 002_create_wallets_table.up.sql
│   ├── 002_create_wallets_table.down.sql
│   ├── 003_create_transactions_table.up.sql
│   └── 003_create_transactions_table.down.sql
├── internal/
│   ├── database/           # Database connection
│   │   └── database.go
│   ├── models/             # Domain models
│   │   ├── user.go
│   │   ├── wallet.go
│   │   └── transaction.go
│   ├── repositories/       # Data access layer
│   │   ├── user_repository.go
│   │   ├── wallet_repository.go
│   │   └── transaction_repository.go
│   ├── services/           # Business logic layer
│   │   ├── user_service.go
│   │   ├── wallet_service.go
│   │   └── transaction_service.go
│   └── handlers/           # HTTP request handlers
│       ├── response.go
│       ├── user_handler.go
│       ├── wallet_handler.go
│       └── transaction_handler.go
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── .env.example            # Example environment variables
├── .gitignore              # Git ignore rules
└── README.md               # This file
```

## Design Decisions

### 1. No Stored Balances

**Decision**: Balances are never stored in the database; they are always computed from transactions.

**Rationale**:
- Eliminates data consistency issues
- Single source of truth (transactions)
- Prevents balance drift/corruption
- Simpler to audit and debug

**Implementation**: All balance queries use SQL aggregation:
```sql
COALESCE(
  SUM(CASE 
    WHEN t.type = 'income' THEN t.amount
    WHEN t.type = 'expense' THEN -t.amount
    ELSE 0
  END),
  0
) AS balance
```

### 2. Immutable Transactions

**Decision**: Transactions cannot be updated or deleted once created.

**Rationale**:
- Maintains complete financial history
- Prevents accidental data loss
- Simplifies concurrent access
- Audit-friendly

**Enforcement**: 
- No update/delete methods in repository layer
- Database comment documents immutability policy
- Corrections require creating offsetting transactions

### 3. Database-Level Constraints

**Decision**: Critical business rules enforced at PostgreSQL level.

**Rationale**:
- Defense in depth
- Protection against bugs in application code
- Data integrity even if API is bypassed
- Clear schema documentation

**Constraints Implemented**:
- `CHECK (amount > 0)` on transactions
- `ENUM` type for transaction_type
- `UNIQUE(user_id, name)` on wallets
- Foreign key constraints with `ON DELETE CASCADE`

### 4. Decimal Library for Money

**Decision**: Use `shopspring/decimal` instead of float64.

**Rationale**:
- Floats cause rounding errors in financial calculations
- Decimal provides exact arithmetic
- Industry standard for money handling

**Implementation**: 
- All monetary values stored as `NUMERIC(19, 4)` in PostgreSQL
- Represented as strings in JSON to avoid JavaScript float issues
- Parsed and validated using `decimal` library

### 5. Clean Architecture Layers

**Decision**: Strict separation between handlers, services, and repositories.

**Rationale**:
- Clear responsibilities
- Easier to test
- Can swap implementations
- Maintainable codebase

**Layer Responsibilities**:
- **Handlers**: HTTP concerns (parsing, status codes, JSON)
- **Services**: Business logic (validation, orchestration)
- **Repositories**: Data access (SQL queries only)

### 6. Explicit SQL Queries

**Decision**: Write SQL queries explicitly, no ORM.

**Rationale**:
- Full control over queries
- Easy to optimize
- No hidden performance issues
- Clear what's happening in database

### 7. UUID for Primary Keys

**Decision**: Use UUIDs instead of auto-incrementing integers.

**Rationale**:
- Can generate IDs in application layer
- No coordination needed across services
- Prevents enumeration attacks
- Better for distributed systems

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK`: Successful GET request
- `201 Created`: Successful POST request
- `400 Bad Request`: Invalid input or validation failure
- `404 Not Found`: Resource doesn't exist
- `405 Method Not Allowed`: Wrong HTTP method
- `409 Conflict`: Duplicate resource (e.g., email or wallet name)
- `500 Internal Server Error`: Unexpected server error

Error responses follow this format:
```json
{
  "error": "descriptive error message"
}
```

## Validation Rules

### User Creation
- `name`: Required, non-empty after trimming
- `email`: Optional, must be valid email format if provided

### Wallet Creation
- `user_id`: Required, valid UUID, user must exist
- `name`: Required, non-empty, unique per user
- `currency`: Optional, 3-letter code if provided

### Transaction Creation
- `wallet_id`: Required, valid UUID, wallet must exist
- `type`: Required, must be "income" or "expense"
- `amount`: Required, valid decimal, must be positive
- `description`: Optional

## Testing

### Interactive Testing with Swagger UI

The easiest way to test the API is through the Swagger UI:

1. Start the server: `go run main.go`
2. Open [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
3. Use the "Try it out" button on any endpoint
4. Fill in the request parameters
5. Click "Execute" to send the request
6. View the response

### Manual Testing with curl

```bash
# Create a user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'

# Get user profile
curl http://localhost:8080/users/{user_id}

# Create a wallet
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -d '{"user_id":"uuid","name":"Savings","currency":"KES"}'

# Add income
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"wallet_id":"uuid","type":"income","amount":"10000","description":"Salary"}'

# Add expense
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"wallet_id":"uuid","type":"expense","amount":"2000","description":"Groceries"}'

# Get wallet details
curl http://localhost:8080/wallets/{wallet_id}
```

## Security Considerations

**Current State**: This is a backend-only API without authentication.

**Production Requirements** (not implemented):
- Authentication (JWT, API keys, etc.)
- Authorization (user can only access their own data)
- Rate limiting
- HTTPS/TLS
- Input sanitization for SQL injection (using parameterized queries)
- CORS configuration

## Performance Considerations

### Current Optimizations
- Database indexes on foreign keys
- Parameterized queries (prepared statements)
- SQL aggregation instead of application-level loops
- Connection pooling via `database/sql`

### Scaling Considerations
- Balance computation happens on every request
- For high-volume systems, consider:
  - Read replicas for GET requests
  - Caching layer (Redis) with cache invalidation
  - Materialized views for balance computation
  - Partitioning transactions table by date

## Future Enhancements (Not Implemented)

These features are explicitly NOT included per requirements:
- Authentication/Authorization
- User login/sessions
- Transaction categories
- Budget tracking
- Reports/analytics
- Multi-currency conversion
- Recurring transactions
- Transaction editing/deletion
- Soft deletes
- Audit logs
- GraphQL API
- WebSocket notifications

## License

This is a demonstration project for educational purposes.

## Contact

For questions or issues, please refer to the project repository.
