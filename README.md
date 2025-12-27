# URL Shortener

A simple URL Shortener built using Go and MongoDB with a minimal HTML/CSS frontend.

## Features
- Shorten long URLs
- Redirect using short URLs
- Click count tracking
- REST API backend
- Simple frontend

## API Endpoints

### POST /shorten
```json
{
  "url": "https://example.com"
}
