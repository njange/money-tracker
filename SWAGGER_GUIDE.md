# Swagger API Documentation Guide

## 🎯 Quick Start

### Accessing Swagger UI

1. **Start the server:**
   ```bash
   go run main.go
   ```

2. **Open Swagger UI in your browser:**
   ```
   http://localhost:8080/swagger/index.html
   ```

## 📖 Using Swagger UI

### Overview
The Swagger UI provides interactive documentation for all API endpoints. You can:
- View complete API specifications
- See request/response models
- Test endpoints directly from the browser
- View example requests and responses

### Testing Endpoints

#### 1. Create a User
1. Navigate to **POST /users** endpoint
2. Click **"Try it out"**
3. Edit the request body:
   ```json
   {
     "name": "John Doe",
     "email": "john@example.com"
   }
   ```
4. Click **"Execute"**
5. Copy the returned user ID for next steps

#### 2. Get User Profile
1. Navigate to **GET /users/{id}** endpoint
2. Click **"Try it out"**
3. Paste the user ID from step 1
4. Click **"Execute"**
5. View the user profile with wallets and balances

#### 3. Create a Wallet
1. Navigate to **POST /wallets** endpoint
2. Click **"Try it out"**
3. Edit the request body:
   ```json
   {
     "user_id": "paste-user-id-here",
     "name": "Savings",
     "currency": "KES"
   }
   ```
4. Click **"Execute"**
5. Copy the returned wallet ID

#### 4. Add Transactions
1. Navigate to **POST /transactions** endpoint
2. Click **"Try it out"**
3. Add income:
   ```json
   {
     "wallet_id": "paste-wallet-id-here",
     "type": "income",
     "amount": "50000.00",
     "description": "Monthly salary"
   }
   ```
4. Click **"Execute"**
5. Repeat with different amounts and types

#### 5. View Wallet Details
1. Navigate to **GET /wallets/{id}** endpoint
2. Click **"Try it out"**
3. Paste the wallet ID
4. Click **"Execute"**
5. See the computed balance and all transactions

## 🔍 Understanding the Documentation

### Endpoint Information
Each endpoint shows:
- **HTTP Method** (GET, POST, etc.)
- **Path** with parameters
- **Description** of what it does
- **Request Body** schema (for POST)
- **Response** examples with status codes
- **Error Responses** for different scenarios

### Request Parameters
- **Path Parameters**: Required IDs in the URL (e.g., `/users/{id}`)
- **Body Parameters**: JSON payload for POST requests
- **Required vs Optional**: Marked clearly in the schema

### Response Codes
- **200 OK**: Successful GET request
- **201 Created**: Successful POST request
- **400 Bad Request**: Invalid input
- **404 Not Found**: Resource doesn't exist
- **409 Conflict**: Duplicate resource

## 🎨 Features

### Model Schemas
Click on any model name to expand its schema:
- `User`: User model with ID, name, email
- `Wallet`: Wallet model with currency
- `Transaction`: Transaction with type and amount
- `UserProfile`: User with wallets and balances
- `WalletDetails`: Wallet with transactions and balance

### Example Values
Each model includes example values showing the expected format and data types.

### Validation Rules
Hover over fields to see:
- Required fields
- Data formats (UUID, decimal, string)
- Constraints (positive amounts, valid types)

## 🛠️ Regenerating Documentation

If you modify API annotations or add new endpoints:

```bash
# Using go run
go run github.com/swaggo/swag/cmd/swag@latest init --parseDependency --parseInternal

# Or using make
make swagger
```

This regenerates the `docs/` folder with updated specifications.

## 📝 API Annotations

Swagger documentation is generated from comments in the code:

### Main Application (main.go)
```go
// @title Money Tracker API
// @version 1.0
// @description API description here
// @host localhost:8080
// @BasePath /
```

### Handler Methods
```go
// CreateUser godoc
// @Summary Create a new user
// @Description Detailed description
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.CreateUserRequest true "User request"
// @Success 201 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
```

## 🔗 Additional Resources

### Swagger Specification Files
- **JSON**: `http://localhost:8080/swagger/doc.json`
- **YAML**: Available in `docs/swagger.yaml`

### OpenAPI Tools
You can import the Swagger JSON into:
- **Postman**: Import collection from URL
- **Insomnia**: Import from URL
- **API Client Tools**: Any OpenAPI-compatible tool

## 💡 Tips

1. **Save IDs**: When testing, save returned IDs to use in subsequent requests
2. **Clear Format**: Use proper JSON formatting in request bodies
3. **Check Schemas**: Review model schemas before making requests
4. **Error Messages**: Read error responses for validation details
5. **Copy Examples**: Use provided examples as templates

## 🚀 Production Considerations

For production deployments:
- Update `@host` annotation to your actual domain
- Add authentication/authorization documentation
- Consider generating client SDKs from the OpenAPI spec
- Version your API documentation
- Keep Swagger UI behind authentication if needed
