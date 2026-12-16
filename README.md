## Web Programming Final Project Group 2

|Name|NRP|Class|
|--|--|--|
| Naura Rizky Ameira | 5025251001 | IUP | 
| Khumaidy Syafiq El Maududy | 5025251012 | IUP | 
| Padhang Abiyu Fikri | 5025251014 | IUP | 

## Project Overview
Personal Expense Tracker is a web-based financial management application designed to help users monitor, record, and analyze their personal income and expenses.

The application allows users to manage financial transactions, create monthly budgets, categorize their spending, and generate financial reports. By integrating external APIs, the system can also provide real-time currency exchange information to support users who manage transactions in different currencies.

The main goal is to help users develop better financial habits through organized transaction records and clear financial insights.

## Problems to Solve
Many people struggle to manage their personal finances because they:
- Do not keep track of their daily expenses.
- Have difficulty identifying where their money goes.
- Often exceed their monthly spending budgets.
- Find it difficult to evaluate their financial habits.
- Need to manually calculate expenses when dealing with different currencies.
Our application aims to solve these problems by providing one centralized platform for personal financial management.

## Project Directory Structure
```
FP_PemWeb_PersonalExpenseTracker/
│
├── README.md
├── .gitignore
├── .env.example
├── go.mod
│
├── cmd/
│   └── server/
│       └── main.go
│
├── config/
│   └── config.go
│
├── database/
│   ├── connection.go
│   ├── migrations/
│   │   └── 001_create_tables.sql
│   └── seeders/
│       └── seed.go
│
├── internal/
│   ├── auth/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── authorization.go
│   │   └── ratelimit.go
│   │
│   ├── category/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── transaction/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── budget/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── analytics/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   └── currency/
│       ├── handler.go
│       ├── service.go
│       ├── repository.go
│       ├── model.go
│       └── external_api.go
│
├── routes/
│   └── routes.go
│
├── frontend/
│   ├── index.html
│   ├── login.html
│   ├── register.html
│   ├── dashboard.html
│   ├── transactions/
│   │   └── transactions.html
│   ├── budgets/
│   │   └── budgets.html
│   ├── analytics/
│   │   └── analytics.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       ├── auth.js
│       ├── transactions.js
│       ├── budgets.js
│       └── analytics.js
│
├── tests/
│   ├── auth_test.go
│   ├── transaction_test.go
│   ├── budget_test.go
│   └── analytics_test.go
│
└── docs/
    ├── ERD.md
    └── API_DOCUMENTATION.md
```
## Development Setup

### Prerequisites
- Go 1.27.4 or later

### Installation

Clone the repository:

```bash
git clone https://github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker.git
cd FP_PemWeb_PersonalExpenseTracker
```

### Environment Configuration

Copy the environment template:

```powershell
Copy-Item .env.example .env
```

Configure the environment variables in `.env` according to your local setup.

### Install Dependencies

```bash
go mod download
```

### Run the Application

```bash
go run ./cmd/server
```

The application runs at:

`http://localhost:8080`

### Health Check

Open another terminal and execute:

```powershell
Invoke-WebRequest http://localhost:8080/health -UseBasicParsing
```

Expected response:

```text
Personal Expense Tracker is running!
```

> Note: The current application provides an initial HTTP server and health check endpoint. Database integration and application features will be implemented in subsequent development tasks.
