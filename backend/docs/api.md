# Family Accounting API Documentation

## Base URL

```
http://localhost:<port>/api
```

## Health Check

### Check API Health

**Endpoint:** `GET /health`

**Description:** Returns the health status of the API.

**Response:**
```json
{
  "status": "healthy"
}
```

**Status Codes:**
- `200 OK` - API is healthy

---

## Authentication

The API uses JWT (JSON Web Token) based authentication. Protected endpoints require a valid JWT token to be included in the Authorization header.

### Login

**Endpoint:** `POST /api/auth/login`

**Description:** Authenticates a user and returns a JWT token for accessing protected endpoints.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "your-password"
}
```

**Request Fields:**
- `email` (string, required) - User email address
- `password` (string, required) - User password

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Status Codes:**
- `200 OK` - Login successful, token returned
- `400 Bad Request` - Invalid request body
- `401 Unauthorized` - Invalid credentials
- `405 Method Not Allowed` - Invalid HTTP method

### Using Authentication

For protected endpoints, include the JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

**Protected Endpoints:**
- All `/api/transactions` endpoints
- All `/api/total-savings` endpoints

**Authentication Errors:**
- `401 Unauthorized` - Missing, invalid, or expired token

---

## Transactions

**Note:** All transaction endpoints require authentication. Include a valid JWT token in the Authorization header.

### Get All Transactions

**Endpoint:** `GET /api/transactions`

**Description:** Retrieves all transactions from the system.

**Response:**
```json
{
  "data": [
    {
      "id": "uuid-string",
      "name": "Transaction name",
      "date": "2024-01-01",
      "value": 100.50,
      "currency": "USD"
    }
  ],
  "time": 1500000,
  "success": true
}
```

**Status Codes:**
- `200 OK` - Successfully retrieved transactions
- `500 Internal Server Error` - Failed to retrieve transactions

---

### Create Transaction

**Endpoint:** `POST /api/transactions`

**Description:** Creates a new transaction. ID will be auto-generated if not provided.

**Request Body:**
```json
{
  "name": "Transaction name",
  "date": "2024-01-01",
  "value": 100.50,
  "currency": "USD"
}
```

**Request Fields:**
- `name` (string, required) - Transaction name
- `date` (string, required) - Transaction date
- `value` (number, required) - Transaction amount
- `currency` (string, required) - Currency code (see supported currencies below)

**Response:**
```json
{
  "time": 1200000,
  "success": true
}
```

**Status Codes:**
- `200 OK` - Transaction created successfully
- `400 Bad Request` - Invalid request body or transaction validation failed
- `500 Internal Server Error` - Failed to create transaction

---

### Update Transaction

**Endpoint:** `PUT /api/transactions`

**Description:** Updates an existing transaction.

**Request Body:**
```json
{
  "id": "uuid-string",
  "name": "Updated transaction name",
  "date": "2024-01-01",
  "value": 150.75,
  "currency": "EUR"
}
```

**Request Fields:**
- `id` (string, required) - Transaction ID
- `name` (string, required) - Transaction name
- `date` (string, required) - Transaction date
- `value` (number, required) - Transaction amount
- `currency` (string, required) - Currency code (see supported currencies below)

**Response:**
```json
{
  "time": 1300000,
  "success": true
}
```

**Status Codes:**
- `200 OK` - Transaction updated successfully
- `400 Bad Request` - Invalid request body or transaction validation failed
- `500 Internal Server Error` - Failed to update transaction

---

### Delete Transaction

**Endpoint:** `DELETE /api/transactions`

**Description:** Deletes a transaction by ID.

**Request Body:**
```json
{
  "id": "uuid-string"
}
```

**Request Fields:**
- `id` (string, required) - Transaction ID to delete

**Response:**
```json
{
  "time": 1100000,
  "success": true
}
```

**Status Codes:**
- `200 OK` - Transaction deleted successfully
- `400 Bad Request` - Invalid request body
- `500 Internal Server Error` - Failed to delete transaction

---

## Total Savings

**Note:** All total savings endpoints require authentication. Include a valid JWT token in the Authorization header.

### Get Total Savings

**Endpoint:** `GET /api/total-savings`

**Description:** Retrieves the total savings aggregated by currency with USD equivalents.

**Response:**
```json
{
  "data": {
    "currencies": [
      {
        "currency": "USD",
        "value": 1000.50,
        "usd_value": 1000.50
      },
      {
        "currency": "EUR",
        "value": 500.00,
        "usd_value": 550.00
      }
    ],
    "total_usd": 1550.50
  },
  "time": 1500000,
  "success": true
}
```

**Status Codes:**
- `200 OK` - Successfully retrieved total savings
- `405 Method Not Allowed` - Invalid HTTP method
- `500 Internal Server Error` - Failed to retrieve total savings

---

## Data Models

### Transaction

```json
{
  "id": "string",
  "name": "string",
  "date": "string",
  "value": "number",
  "currency": "string"
}
```

**Fields:**
- `id` - UUID string, auto-generated when creating new transactions
- `name` - Transaction name (required, non-empty)
- `date` - Transaction date (required, non-empty)
- `value` - Transaction amount as floating-point number
- `currency` - Currency code (required, must be one of the supported currencies)

**Supported Currencies:**
- `USD` - US Dollar
- `EUR` - Euro
- `RUB` - Russian Ruble
- `GEL` - Georgian Lari
- `AED` - UAE Dirham
- `BTC` - Bitcoin
- `USDT` - Tether

---

## CORS Configuration

The API allows requests from all origins with the following configuration:
- **Allowed Origins:** `*`
- **Allowed Methods:** `GET, POST, PUT, DELETE, OPTIONS`
- **Allowed Headers:** `Content-Type, Authorization`

---

## Response Time

All transaction endpoints include a `time` field in the response body indicating the execution duration in nanoseconds.
