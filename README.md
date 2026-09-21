# 🎓 Alumni App — PostgreSQL

A backend REST API for an Alumni Management System built with **Go** and **Fiber**, using **PostgreSQL** as the primary database.

The application provides API services for managing alumni data with authentication, role-based access control, and soft delete functionality.

## 🚀 Features

* 🔐 **JWT Authentication** — Secure authentication using JSON Web Token.
* 👥 **Role-Based Access Control** — Different access permissions based on user roles.
* 🎓 **Alumni Management** — Manage alumni information and related data.
* 🗃️ **PostgreSQL Database** — Relational database for storing application data.
* ♻️ **Soft Delete** — Records can be marked as deleted without permanently removing them from the database.
* 🛡️ **Middleware** — Middleware for authentication, authorization, and request processing.
* 📡 **RESTful API** — Backend services are exposed through REST API endpoints.

## 🛠️ Tech Stack

| Technology | Purpose                        |
| ---------- | ------------------------------ |
| Go         | Backend programming language   |
| Fiber      | Web framework                  |
| PostgreSQL | Relational database            |
| JWT        | Authentication & authorization |
| Git        | Version control                |

## 📂 Project Structure

```text
Alumni-App-PostgreSQL/
├── app/           # Application components
├── config/        # Application configuration
├── database/      # Database configuration and operations
├── logs/          # Application logs
├── middleware/    # Authentication and authorization middleware
├── route/         # API route definitions
├── utils/         # Utility functions
├── main.go        # Application entry point
├── go.mod         # Go module definition
└── go.sum         # Go dependency checksums
```

## ⚙️ Getting Started

### Prerequisites

Make sure you have the following installed:

* [Go](https://go.dev/)
* PostgreSQL
* Git

### 1. Clone the Repository

```bash
git clone https://github.com/shendytria/Alumni-App-PostgreSQL.git
cd Alumni-App-PostgreSQL
```

### 2. Configure Environment Variables

Create a `.env` file based on the environment variables required by the application.

Example:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=alumni_db

JWT_SECRET=your_secret_key
```

> Adjust the variable names according to the configuration used in the project.

### 3. Install Dependencies

```bash
go mod download
```

### 4. Run the Application

```bash
go run main.go
```

The API will run according to the port configured in the application.

## 🔐 Authentication

The API uses **JWT-based authentication** to protect endpoints that require an authenticated user.

After successful login, the generated token can be used to access protected endpoints.

```text
Authorization: Bearer <your-token>
```

## 👥 Authorization

The application implements **role-based access control (RBAC)** to restrict access to specific resources and operations based on the authenticated user's role.

## 🗃️ Database

The application uses **PostgreSQL** as its relational database.

The database layer is organized under:

```text
database/
```

and is responsible for handling database connections and data operations.

## ♻️ Soft Delete

The application implements soft delete to preserve existing records while marking them as deleted.

This approach allows deleted records to remain available in the database rather than being permanently removed.

## 📌 Project Purpose

This project was developed as a backend application project to implement a structured **REST API for alumni data management** while applying concepts such as:

* REST API development
* Authentication & authorization
* Database management
* Middleware implementation
* Role-based access control
* Soft delete
* Backend application architecture

## 👩🏻‍💻 Developer

**Shendy Tria Amelyana**

D4 Teknik Informatika — Universitas Airlangga

```
