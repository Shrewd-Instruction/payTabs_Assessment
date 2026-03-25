# Transaction Processing Engine

This is a backend service built in Go that handles card transactions(withdrawals and top-ups). It keeps track of card balances and transaction history in memory, and validates every request against stored card data before doing anything.


---

## What it's built with

- Go 1.21+ using only the standard library (no external frameworks)
- All data lives in memory — no database needed
- PINs are never stored as plain text, only as SHA-256 hashes
- Concurrent requests are handled safely using `sync.RWMutex` (added Functionality to tackle concurrency problem)

---

## Project Overview

```
payTabs_Assessment/
├── main.go
├── go.mod
├── postman/
│   ├── Transaction-Engine.postman_collection.json
│   └── Transaction-Engine.postman_environment.json
└── internal/
    ├── handler/      HTTP GET AND POST 
    ├── service/      Transaction rules  and validation
    ├── store/        In-memory data store
    ├── models/       Card structure && Transaction structure and format
    └── utils/        Hashing and JSON helpers
```
The handler deals with HTTP, the service deals with rules, and the store deals with data.

---

## Prerequisite and Setup

Go 1.21 or later
Curl
Postman

Setup:
-cd payTabs_Assessment or from foldr launch terminal 
-in terminal run:
-go run ./main.go
-server on port 8080 by default. If want a different port run in terminal:

  PORT=3000 go run ./main.go

-Successfully executing will show output in terminal:
  Transaction Processing Engine listening on port 3000


---

## Cards i've added

When the server starts, these four cards are already in memory.

- `4716284539172073` — Steve — PIN `1125` — balance 1000 — ACTIVE
- `4987654321098765` — Lisa — PIN `5678` — balance 2500 — ACTIVE
- `4000000000000001` — MS Virat — PIN `0000` — balance 500 — ACTIVE
- `4000000000000002` — Sachin — PIN `9999` — balance 750 — BLOCKED

---

## Transaction endpoints

1. GET `/health` — server check if it is alive or not
2. POST `/api/transaction` — submit a withdraw or topup
3. GET `/api/card/balance/{cardNumber}` — check for card balance
4. GET `/api/card/transactions/{cardNumber}` — transaction history on specified cardnumber

### Response codes

- `00` — transaction Success
- `05` — card doesn’t exist or is blocked 
- `06` — wrong PIN
- `99` — balance not enough to withdraw
- `12` — invalid request type(example negative value)

---

## API Testing with curl

ensure curl is installed

All of these assume the server is running on port 3000. For diffrent port change '3000' to current running port number

### Check the server is up

```bash
curl http://localhost:3000/health
```

```json
{"status":"ok"}
```

---

### Check a card's balance

```bash
curl http://localhost:3000/api/card/balance/4716284539172073
```

```json
{
  "balance": 1000,
  "cardNumber": "4716284539172073",
  "respCode": "00",
  "status": "SUCCESS"
}
```

If the card doesn't exist:

```bash
curl http://localhost:3000/api/card/balance/9999999999999999
```

```json
{
  "message": "invalid card",
  "respCode": "05",
  "status": "FAILED"
}
```

---

### Get transaction history

```bash
curl http://localhost:3000/api/card/transactions/4716284539172073
```

```json
{
  "cardNumber": "4716284539172073",
  "respCode": "00",
  "status": "SUCCESS",
  "transactions": []
}
```

The transactions list will fill up as you make POST requests.

---

### Make a transaction

**Withdraw 200:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4716284539172073","pin":"1125","type":"withdraw","amount":200}'
```

```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```

**Top up 500:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4716284539172073","pin":"1125","type":"topup","amount":500}'
```

```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 1500
}
```

**Card not found:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"9999999999999999","pin":"1234","type":"withdraw","amount":100}'
```

```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "invalid card"
}
```

**Blocked card (Sachin's card):**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4000000000000002","pin":"9999","type":"withdraw","amount":100}'
```

```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "invalid card"
}
```

**Wrong PIN:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4716284539172073","pin":"0000","type":"withdraw","amount":100}'
```

```json
{
  "status": "FAILED",
  "respCode": "06",
  "message": "invalid PIN"
}
```

**Not enough balance:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4716284539172073","pin":"1125","type":"withdraw","amount":9999}'
```

```json
{
  "status": "FAILED",
  "respCode": "99",
  "message": "insufficient balance"
}
```

**Invalid transaction type:**

```bash
curl -X POST http://localhost:3000/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4716284539172073","pin":"1125","type":"transfer","amount":100}'
```

```json
{
  "status": "FAILED",
  "respCode": "12",
  "message": "invalid transaction type"
}
```

---

## API Testing with Postman

two files in the `postman/` folder:

- `Transaction-Engine.postman_collection.json` — all requests with saved example responses
- `Transaction-Engine.postman_environment.json` — environment variables (`baseUrl`, `cardNumber`, `pin`)

To use postman:

1. Open Postman and click import in the top left
2. Import both files from the `postman/` folder(mentioned above)
3. In the top right corner, select transaction engine - local as the environment
4. Start the server with `PORT=3000 go run ./main.go`
5. Pick any request from the collection and hit send

All endpoints can be tested 

---

## Running the test file in modules
go test ./...

With the race detector :
go test -race ./...

For full output showing each test by name:
go test -v -race ./...

