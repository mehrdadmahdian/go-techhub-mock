# Go TechHub Mock Server

A Go-based mock server for the Personalization API that runs on port 2222.

## Features

- **Personalization Endpoint**: `/v1/personalize/` - POST endpoint that returns randomized rankings based on request data
- **Health Check**: `/health/` - GET endpoint for health monitoring
- **Request-based Randomization**: Rankings are deterministically randomized based on user ID, search ID, and location ID for consistent responses
- **OpenAPI Compliant**: Follows the provided OpenAPI 3.1.0 specification

## Quick Start

1. **Install Dependencies**:
   ```bash
   go mod tidy
   ```

2. **Run the Server**:
   ```bash
   go run .
   ```

3. **Test the Server**:
   The server will start on port 2222. You can test it with:
   
   **Health Check**:
   ```bash
   curl http://localhost:2222/health/
   ```
   
   **Personalization Request**:
   ```bash
   curl -X POST http://localhost:2222/v1/personalize/ \
     -H "Content-Type: application/json" \
     -H "x-access-token: your-token" \
     -d '{
       "common": {
         "userid": "06092b884d9fa34ad61ca73afa70a738",
         "locationid": "36720",
         "startson": "2022-02-22",
         "endson": "2022-02-25",
         "locationtype": "city",
         "requesttimestamp": "2022-01-05 04:00:43",
         "searchid": "456",
         "roomconfiguration": "[A|A]"
       },
       "offers": {
         "clusterid": [9055565, 9231712, 9215772, 9527861, 7144759],
         "score": [0.85, 0.72, 0.91, 0.68, 0.79]
       }
     }'
   ```

## API Endpoints

### POST /{version}/personalize/

Personalizes offer rankings based on user data and preferences.

**Parameters**:
- `version`: API version (currently only "v1" is supported)

**Request Body**:
```json
{
  "common": {
    "userid": "string",
    "locationid": "string", 
    "startson": "string",
    "endson": "string",
    "locationtype": "string",
    "requesttimestamp": "string",
    "searchid": "string",
    "roomconfiguration": "string"
  },
  "offers": {
    "clusterid": [int],
    "score": [float]
  }
}
```

**Response**:
```json
{
  "final_rank": [int],
  "ltr_rank": [int], 
  "perso_rank": [int] | null,
  "history_available": boolean
}
```

### GET /health/

Returns the health status of the server.

**Response**: `"OK"`

## Implementation Details

- **Deterministic Randomization**: Rankings are shuffled based on user ID, search ID, and location ID to ensure consistent responses for the same input
- **History Simulation**: Users with even hash values are considered to have history available
- **Validation**: Request validation follows OpenAPI specification requirements
- **CORS Support**: Includes CORS headers for cross-origin requests

## Dependencies

- [Gin Web Framework](https://github.com/gin-gonic/gin) - HTTP web framework for Go