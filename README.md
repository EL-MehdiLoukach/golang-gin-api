# Golang Gin API with MongoDB and OpenWeatherMap Integration

A comprehensive RESTful API built with Go, Gin framework, and MongoDB that demonstrates modern backend development practices including authentication, CRUD operations, weather API integration, and production-ready features.

## 🚀 Features

### Core Functionality
- **Full CRUD Operations** for Users, Products, and Orders
- **JWT Authentication** with access and refresh tokens
- **Role-based Access Control** (Admin/User roles)
- **OpenWeatherMap API Integration** for weather data
- **Rate Limiting** and security middleware
- **MongoDB** with schema validation
- **Docker** containerization for easy deployment

### Security Features
- **Password Hashing** with bcrypt
- **JWT Token Management** with expiration
- **API Key Generation** for users
- **CORS Configuration**
- **Security Headers** middleware
- **Input Validation** and sanitization

### Production Ready
- **Health Check** endpoints
- **Graceful Shutdown**
- **Request Logging**
- **Error Handling** with structured responses
- **Environment Configuration**
- **Database Connection Pooling**

## 📋 Prerequisites

- **Docker** and **Docker Compose** (recommended)
- **Go 1.21+** (for local development)
- **MongoDB** (if running locally)
- **OpenWeatherMap API Key** (free at [openweathermap.org](https://openweathermap.org/api))

## 🛠️ Quick Start

### 1. Clone the Repository

```bash
git clone <your-repository-url>
cd golang-gin-api
```

### 2. Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env file and add your OpenWeatherMap API key
nano .env
```

**Required Environment Variables:**
```env
# OpenWeatherMap API Configuration
OPENWEATHER_API_KEY=your-api-key-here

# JWT Configuration (change in production)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
```

### 3. Start with Docker (Recommended)

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api
```

### 4. Verify Installation

```bash
# Check health
curl http://localhost:8080/health

# Expected response:
{
  "success": true,
  "message": "Service is healthy",
  "data": {
    "status": "healthy",
    "timestamp": "2024-01-01T12:00:00Z",
    "version": "1.0.0",
    "services": {
      "database": "connected",
      "weather": "available"
    }
  }
}
```

## 🔧 Services

| Service | URL | Description |
|---------|-----|-------------|
| **API** | http://localhost:8080 | Main application |
| **MongoDB** | localhost:27017 | Database |
| **Mongo Express** | http://localhost:8081 | Database admin UI |

### Default Credentials

**MongoDB:**
- Username: `admin`
- Password: `password123`

**Mongo Express:**
- Username: `admin`
- Password: `admin123`

**Sample Users:**
- Admin: `admin@example.com` / `admin123`
- User: `test@example.com` / `password123`

## 📚 API Documentation

### Authentication Endpoints

#### Register User
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "user"
}
```

#### Login
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

#### Refresh Token
```bash
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "your-refresh-token"
}
```

### Weather Endpoints

#### Current Weather by City
```bash
GET /api/v1/weather/current/city?city=London&units=metric&country=UK
```

#### Current Weather by Coordinates
```bash
GET /api/v1/weather/current/coordinates?lat=51.5074&lon=-0.1278&units=metric
```

#### Weather Forecast
```bash
GET /api/v1/weather/forecast/city?city=London&days=5&units=metric
```

### Protected Endpoints (Require Authentication)

Add `Authorization: Bearer <your-jwt-token>` header to all protected requests.

#### User Profile
```bash
# Get profile
GET /api/v1/profile

# Update profile
PUT /api/v1/profile
Content-Type: application/json

{
  "first_name": "John",
  "last_name": "Smith"
}

# Change password
POST /api/v1/profile/change-password
Content-Type: application/json

{
  "current_password": "oldpassword",
  "new_password": "newpassword123"
}

# Regenerate API key
POST /api/v1/profile/regenerate-api-key
```

### Admin Endpoints (Require Admin Role)

#### User Management
```bash
# List all users
GET /api/v1/admin/users?page=1&limit=10

# Get user by ID
GET /api/v1/admin/users/{user_id}

# Create user
POST /api/v1/admin/users
Content-Type: application/json

{
  "username": "newuser",
  "email": "newuser@example.com",
  "password": "password123",
  "first_name": "New",
  "last_name": "User",
  "role": "user"
}

# Update user
PUT /api/v1/admin/users/{user_id}
Content-Type: application/json

{
  "first_name": "Updated",
  "is_active": true
}

# Delete user
DELETE /api/v1/admin/users/{user_id}
```

## 🏗️ Project Structure

```
golang-gin-api/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── auth/
│   │   └── auth.go            # Authentication service
│   ├── config/
│   │   └── config.go          # Configuration management
│   ├── database/
│   │   └── database.go        # Database connection
│   ├── handlers/
│   │   └── handlers.go        # HTTP handlers
│   ├── middleware/
│   │   ├── auth.go           # JWT authentication
│   │   ├── cors.go           # CORS handling
│   │   ├── logging.go        # Request logging
│   │   ├── ratelimit.go      # Rate limiting
│   │   └── security.go       # Security headers
│   ├── models/
│   │   ├── user.go           # User models
│   │   ├── product.go        # Product models
│   │   ├── order.go          # Order models
│   │   ├── weather.go        # Weather models
│   │   └── response.go       # API response models
│   ├── services/
│   │   ├── user.go           # User business logic
│   │   ├── product.go        # Product business logic
│   │   ├── order.go          # Order business logic
│   │   └── weather.go        # Weather API integration
│   └── utils/
│       ├── jwt.go            # JWT utilities
│       ├── password.go       # Password utilities
│       └── helpers.go        # Helper functions
├── docker/
│   └── mongo-init.js         # MongoDB initialization
├── docker-compose.yml        # Docker services
├── Dockerfile               # Application container
├── .env.example            # Environment template
├── go.mod                  # Go dependencies
└── README.md              # This file
```

## 🔒 Security Features

### Authentication & Authorization
- **JWT Tokens** with configurable expiration
- **Refresh Token** mechanism
- **Role-based Access Control** (RBAC)
- **Password Hashing** with bcrypt
- **API Key** generation for users

### Security Middleware
- **Rate Limiting** (configurable per IP)
- **CORS** with configurable origins
- **Security Headers** (XSS, CSRF protection)
- **Input Validation** and sanitization

### Database Security
- **Schema Validation** in MongoDB
- **Unique Constraints** on critical fields
- **Indexed Fields** for performance

## 🌤️ Weather API Integration

### Supported Features
- **Current Weather** by city name or coordinates
- **Weather Forecast** (up to 5 days)
- **Multiple Units** (metric, imperial, kelvin)
- **Multiple Languages** support
- **Error Handling** for API failures

### Usage Examples

```bash
# Current weather in London
curl "http://localhost:8080/api/v1/weather/current/city?city=London&units=metric"

# 5-day forecast for New York
curl "http://localhost:8080/api/v1/weather/forecast/city?city=New York&country=US&days=5&units=imperial"

# Weather by coordinates (Paris)
curl "http://localhost:8080/api/v1/weather/current/coordinates?lat=48.8566&lon=2.3522&units=metric"
```

## 🐳 Docker Configuration

### Development Environment
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild and start
docker-compose up --build -d
```

### Production Deployment
```bash
# Use production compose file
docker-compose -f docker-compose.prod.yml up -d

# Scale API instances
docker-compose up --scale api=3 -d
```

## 🧪 Testing

### Manual Testing
```bash
# Test registration
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "role": "user"
  }'

# Test login and save token
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "password123"}' \
  | jq -r '.data.access_token')

# Test protected endpoint
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/profile

# Test weather API
curl "http://localhost:8080/api/v1/weather/current/city?city=London&units=metric"
```

## 📊 Monitoring & Logging

### Health Checks
- **Application Health**: `GET /health`
- **Database Connectivity**: Included in health check
- **Weather API Status**: Included in health check

### Logging
- **Request Logging**: All HTTP requests logged
- **Error Logging**: Structured error responses
- **Performance Metrics**: Request duration tracking

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `GIN_MODE` | Gin mode (debug/release) | `debug` |
| `MONGODB_URI` | MongoDB connection string | `mongodb://localhost:27017` |
| `JWT_SECRET` | JWT signing secret | `your-secret-key` |
| `JWT_EXPIRATION_HOURS` | Access token expiration | `24` |
| `OPENWEATHER_API_KEY` | OpenWeatherMap API key | Required |
| `RATE_LIMIT_REQUESTS_PER_MINUTE` | Rate limit | `100` |

### MongoDB Configuration
- **Database**: `golang_gin_api`
- **Collections**: `users`, `products`, `orders`
- **Validation**: JSON Schema validation enabled
- **Indexes**: Optimized for common queries

## 🚀 Deployment

### Local Development
```bash
# Install dependencies
go mod tidy

# Run locally (requires MongoDB)
go run cmd/main.go
```

### Docker Deployment
```bash
# Production build
docker build -t golang-gin-api .

# Run container
docker run -p 8080:8080 --env-file .env golang-gin-api
```

### Cloud Deployment
- **AWS ECS/EKS**: Use provided Dockerfile
- **Google Cloud Run**: Compatible with container deployment
- **Heroku**: Add Procfile for deployment
- **DigitalOcean App Platform**: Direct Docker deployment

## 🤝 Contributing

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Troubleshooting

### Common Issues

**MongoDB Connection Failed**
```bash
# Check if MongoDB is running
docker-compose ps mongo

# View MongoDB logs
docker-compose logs mongo
```

**API Key Not Working**
```bash
# Verify API key in .env file
grep OPENWEATHER_API_KEY .env

# Test API key directly
curl "https://api.openweathermap.org/data/2.5/weather?q=London&appid=YOUR_API_KEY"
```

**JWT Token Invalid**
```bash
# Check JWT secret configuration
grep JWT_SECRET .env

# Verify token format
echo "Bearer YOUR_TOKEN" | base64 -d
```

### Getting Help

1. **Check Logs**: `docker-compose logs -f api`
2. **Health Check**: `curl http://localhost:8080/health`
3. **Database Status**: Access Mongo Express at http://localhost:8081
4. **Environment**: Verify all required variables in `.env`

## 📞 Support

For questions and support:
- **Issues**: Create a GitHub issue
- **Documentation**: Check this README
- **Examples**: See API documentation above

---

**Built with ❤️ using Go, Gin, and MongoDB**
