# JWT Demo — Go Lang Example

This project demonstrates the JWT authentication workflow from the YouTube video.  
It includes the following features:

- Login endpoint that generates an Access Token and Refresh Token
- Protected endpoint that validates the JWT Access Token
- Refresh endpoint that issues a new Access Token using a Refresh Token
- Examples of expired tokens, invalid signatures, and missing claims
- Using jwt.io to decode and debug tokens

This project is intentionally minimal to make it easy to record screen demonstrations.

---

## How to Run

Make sure you have Go installed:

    go version

Install dependencies and run the server:

    go mod tidy
    go run main.go

The server will start at:

    http://localhost:8080

Or, build and run a Docker image 

    docker build -t jwt-tokens-example .
    docker run -p 8080:80 jwt-tokens-example

---

## Endpoints

### 1. Login (Generate JWT Tokens)

POST /login

Request body:

    {
        "username": "admin",
        "password": "password123"
    }

Example response:

    {
        "access_token": "<JWT>",
        "refresh_token": "<JWT>"
    }

---

### 2. Protected Endpoint (Requires Access Token)

GET /protected

Headers:

    Authorization: Bearer <access_token>

If the token is valid, the server returns:

    You have accessed a PROTECTED resource. Token is valid.

If the token is invalid or expired, the response is:

    401 Unauthorized

---

### 3. Refresh Token (Generate New Access Token)

POST /refresh

Headers:

    Authorization: Bearer <refresh_token>

Example response:

    {
        "access_token": "<new access token>"
    }

---

## What You Can Demonstrate in the Video

### JWT creation

- Demonstrate how claims like sub, iat, exp, and role are added
- Show how the token is signed using HS256
- Explain why the Access Token expires quickly

### Access token validation

- Valid token: access allowed
- Expired token: 401 Unauthorized
- Tampered token: signature does not match

### Refresh Token workflow

- Access Token expires after 1 minute (demo setup)
- Refresh Token produces a new Access Token
- User does not need to log in again

### Debugging JWT tokens

- Use https://jwt.io to decode header and payload
- Show how the token breaks if modified
- Show the exp claim to demonstrate expiration

---

## Notes

- Access tokens are short-lived for demonstration purposes.
- Refresh tokens last longer (7 days), similar to real systems.
- The project uses HS256 for simplicity. RS256 can be added if needed.
- The code is minimal on purpose so the focus stays on token flow.

---

## Support

If you found this project helpful, feel free to share or use it as part of your learning material.
