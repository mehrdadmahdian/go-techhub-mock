# Project Brief: Go TechHub MockServer

## Overview
A Go-based HTTP mock server implementing a personalization API endpoint for a tech hub platform. The server provides endpoints for health checks and personalized ranking responses.

## Core Requirements
- **Language**: Go (minimum version 1.21)
- **Framework**: Fiber v2 for HTTP server
- **Port**: 2222
- **Endpoints**:
  - `GET /health/` - Health check endpoint
  - `POST /:version/personalize/` - Personalization API (v1 only)

## Key Features
- CORS middleware for cross-origin requests
- Input validation with detailed error responses
- Deterministic randomization based on user data
- Conditional personalization ranking based on user history
- OpenAPI specification compliance

## Project Goals
- Provide a lightweight mock server for personalization testing
- Support deterministic responses for consistent testing
- Handle validation errors gracefully with detailed feedback
- Maintain compatibility with existing API contracts

## Success Criteria
- Server builds and runs without errors
- All endpoints respond correctly with valid data
- Input validation works as expected
- Deterministic ranking generation functions properly
