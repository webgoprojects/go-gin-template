![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white) ![HTML5](https://img.shields.io/badge/html5-%23E34F26.svg?style=for-the-badge&logo=html5&logoColor=white) ![React](https://img.shields.io/badge/react-%2320232a.svg?style=for-the-badge&logo=react&logoColor=%2361DAFB) ![macOS](https://img.shields.io/badge/mac%20os-000000?style=for-the-badge&logo=macos&logoColor=F0F0F0)

# Gin Web Framework Template

**A basic template for building Go web applications using the Gin framework.**

## Getting Started
1. **Clone the Repository:**
   ```bash
   git clone https://github.com/your-username/your-repo-name.git
   ```
2. **Install Dependencies:**
   ```bash
   cd your-repo-name
   go mod tidy
   ```
3. **Run the Application:**
   ```bash
   go run main.go
   ```

## Project Structure
```
your-project-name/
├── main.go
├── routers/
│   └── router.go
├── controllers/
│   ├── hello.go
│   ├── contact.go
│   └── health.go
├── models/
│   └── user.go
├── middleware/
│   └── logger.go
├── static/
│   ├── css/
│   │   └── style.css
│   └── js/
│       └── script.js
├── templates/
│   ├── index.html
│   ├── about.html
│   └── contact.html
```

### `main.go`
The entry point of the application. Calls `SetupRouter()` to configure the application and starts the server.

### `routers/router.go`
Centralizes all router configuration including middleware, static files, templates, and route definitions. The `SetupRouter()` function returns a configured Gin engine ready to use.

### `controllers/`
Contains handler functions for different routes:
- **`hello.go`**: Handlers for the `/` and `/about` routes, rendering HTML templates.
- **`contact.go`**: Handler for the `/contact` route, returns contact page information.
- **`health.go`**: Handler for the `/health` endpoint, provides health check status with uptime information.

### `templates/`
Stores HTML templates for rendering dynamic content.

### `static/`
Contains static assets like CSS and JavaScript files.

### `middleware/logger.go`
Defines a custom middleware function to log incoming requests.

## Customization
### Routing
* Modify the `routers/router.go` file to define your desired routes and handlers.

### Templates
* Customize the `templates/index.html`, `templates/about.html`, and `templates/contact.html` files to match your specific design and content needs.

### Static Files
* Add your own CSS, JavaScript, and other static assets to the `static` directory.

## Available Endpoints

### Web Routes
- `GET /` - Home page
- `GET /about` - About page
- `GET /contact` - Contact page

### API Endpoints
- `GET /health` - Health check endpoint that returns application status, timestamp, and uptime

## Additional Considerations
* **Error Handling:** Implement proper error handling using Gin's `c.Error()` method.
* **Database Integration:** Use a database library like GORM or XORM to interact with databases.
* **Session Management:** Use Gin's session middleware for managing user sessions.
* **Security:** Protect your application from common vulnerabilities like SQL injection, XSS, and CSRF.
* **Testing:** Write unit and integration tests to ensure code quality and reliability.
* **Deployment:** Choose a suitable deployment strategy (e.g., Heroku, AWS, GCP) and configure your application accordingly.

By leveraging this template repository, you can quickly set up new Go web projects and focus on building your application's features.
