# 🔗 URL Shortener API

A simple REST API service for shortening URLs and redirecting users to the original links.

The project allows you to:

- create short links from long URLs;
- return an existing short link if it already exists;
- perform HTTP redirects using a short code.

## 🛠 Tech Stack

- **Go**
- **Fiber**
- **MongoDB**
- **Swagger (OpenAPI 2.0)**

## 📦 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/GlobalAA/Link-Shooter-golang.git
cd Link-Shooter-golang
```

### 2. Configure environment variables

Example:

```env
MONGODB_URI=mongodb://localhost:27017/url_shortener
```

### 3. Run the server

```bash
go run main.go
```

The API will be available at:

```
http://localhost:8080
```

---

## 📚 API Documentation

Swagger UI is available at:

```
http://localhost:8080/swagger/
```

## 🔌 API Endpoints

### ➕ Create short link

**POST** `/link/new`

Generates a short link from the original URL. If the link already exists, returns the existing short link.

#### Request body

```json
{
	"original_url": "https://example.com",
	"single": false
}
```

| Field        | Type    | Required | Description             |
| ------------ | ------- | -------- | ----------------------- |
| original_url | string  | ✅       | Original URL to shorten |
| single       | boolean | ❌       | Single-use link         |

#### Responses

| Status | Description           |
| ------ | --------------------- |
| 201    | Link created          |
| 200    | Link already exists   |
| 400    | Bad request           |
| 500    | Internal server error |

#### Example response

```json
{
	"url": "1I4Raq"
}
```

### 🔁 Redirect to original URL

**GET** `/link/{code}`

Finds the original URL by the short code and performs an HTTP redirect.

#### Path parameters

| Parameter | Type   | Description     |
| --------- | ------ | --------------- |
| code      | string | Short link code |

#### Responses

| Status | Description              |
| ------ | ------------------------ |
| 302    | Redirect to original URL |
| 404    | Link not found           |
| 500    | Internal server error    |

## 🧪 Testing

```bash
go test ./...
```

## 📌 Example usage (curl)

```bash
curl -X POST http://localhost:8080/link/new \
  -H "Content-Type: application/json" \
  -d '{"original_url":"https://google.com"}'
```
