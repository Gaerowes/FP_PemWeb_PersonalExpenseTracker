# Database Schema & ERD

## 1. Entity-Relationship Diagram (ERD)

```mermaid
erDiagram
    USERS ||--o{ CATEGORIES : "creates custom"
    USERS ||--o{ TRANSACTIONS : "owns"
    USERS ||--o{ BUDGETS : "sets"
    CATEGORIES ||--o{ TRANSACTIONS : "categorizes"
    CATEGORIES ||--o{ BUDGETS : "limits"

    USERS {
        bigint_unsigned id PK
        varchar full_name
        varchar email UK
        varchar password_hash
        enum role
        enum status
        timestamp created_at
        timestamp updated_at
    }

    CATEGORIES {
        bigint_unsigned id PK
        bigint_unsigned user_id FK "NULL for system default categories"
        varchar name
        enum type
        boolean is_default
        timestamp created_at
        timestamp updated_at
    }

    TRANSACTIONS {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        bigint_unsigned category_id FK
        enum type
        decimal amount
        varchar description
        date transaction_date
        timestamp created_at
        timestamp updated_at
    }

    BUDGETS {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        bigint_unsigned category_id FK
        decimal amount_limit
        tinyint_unsigned month
        smallint_unsigned year
        timestamp created_at
        timestamp updated_at
    }
```

## 2. Table Specifications & Design Notes

### 2.1 `users`

Stores registered accounts for authentication, role-based access control (RBAC), account status management, and ownership of personal financial records.

* `id`: Auto-incrementing primary key (`BIGINT UNSIGNED`).
* `full_name`: Display name (`VARCHAR(100)`, `NOT NULL`).
* `email`: Unique login identifier (`VARCHAR(150)`, `NOT NULL`, `UNIQUE`).
* `password_hash`: Hashed password string (`VARCHAR(255)`, `NOT NULL`).
* `role`: `ENUM('user', 'admin') NOT NULL DEFAULT 'user'`. Admins share the standard personal finance interface for their own data, plus access to an admin panel to add, suspend, or delete users.
* `status`: `ENUM('active', 'suspended') NOT NULL DEFAULT 'active'`. Suspended accounts should be blocked at authentication/session validation middleware.
* `created_at` / `updated_at`: Automatic audit timestamps (`DEFAULT CURRENT_TIMESTAMP` and `ON UPDATE CURRENT_TIMESTAMP`).
* **Indexing:** Unique key on `email` and composite index on `(role, status)` to support admin user-management filtering.

### 2.2 `categories`

Supports both shared system default categories (`user_id IS NULL`, `is_default = TRUE`) and user-owned custom categories (`user_id IS NOT NULL`, `is_default = FALSE`).

* `type`: `ENUM('income', 'expense') NOT NULL`.
* **Foreign Key (`fk_categories_user`):** References `users(id)` with `ON DELETE CASCADE` (so when a user is deleted—including via the admin panel—their custom categories are removed, while system categories with `NULL` `user_id` remain untouched).
* **Indexing:** Index on `(user_id, type)` for fast lookup of available categories per user and transaction type.

### 2.3 `transactions`

Records individual income and expense entries in IDR for v1.

* `type`: `ENUM('income', 'expense') NOT NULL`.
* `amount`: `DECIMAL(15,2) NOT NULL` (`CHECK (amount > 0)`).
* `transaction_date`: `DATE NOT NULL` (supports filtering and analytics by day, month, and year).
* **Foreign Keys:**
  * `fk_transactions_user` $\rightarrow$ `users(id)` (`ON DELETE CASCADE`).
  * `fk_transactions_category` $\rightarrow$ `categories(id)` (`ON DELETE RESTRICT` to prevent accidentally wiping out historical transaction categorization; application logic should block deleting in-use custom categories or reassign them first).
* **Indexing:** Composite indexes on `(user_id, transaction_date)` and `(user_id, type, transaction_date)`, plus an index on `category_id` to speed up monthly summaries, spending breakdowns, and analytics queries.

### 2.4 `budgets`

Defines monthly spending caps per user, category, month, and year.

* `amount_limit`: `DECIMAL(15,2) NOT NULL` (`CHECK (amount_limit >= 0)`).
* `month`: `TINYINT UNSIGNED NOT NULL` (`CHECK (month BETWEEN 1 AND 12)`).
* `year`: `SMALLINT UNSIGNED NOT NULL` (`CHECK (year >= 2000)`).
* **Uniqueness:** A unique key on `(user_id, category_id, month, year)` prevents duplicate budget entries for the same category in the same month/year.
* **Foreign Keys:**
  * `fk_budgets_user` $\rightarrow$ `users(id)` (`ON DELETE CASCADE`).
  * `fk_budgets_category` $\rightarrow$ `categories(id)` (`ON DELETE RESTRICT`).

## 3. Data Isolation & Access Control Rules

1. **Personal Data Isolation (Including Admins):** Financial endpoints (`transactions`, `budgets`, custom `categories`) must always filter by the authenticated user's `user_id`. Even an `admin` only manages their own personal finances in the main tracker interface and cannot view or modify another user's private transactions or budgets unless explicitly designed otherwise.
2. **Admin Panel Guardrails:**
   * Restrict user-management endpoints (create, suspend/activate, delete user) to `role = 'admin'`.
   * Prevent admins from deleting or suspending their own active admin account (and ensure at least one active admin remains).
   * Reject login and API requests from users with `status = 'suspended'`.
3. **Category Ownership & Read-Only Defaults:**
   * When creating/updating a transaction or budget, verify `category_id` belongs to `user_id` or has `user_id IS NULL`.
   * Block `UPDATE`/`DELETE` operations on rows where `is_default = TRUE` (`user_id IS NULL`).

## 4. Agreed MySQL DDL (For Review Prior to Migration)

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    full_name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    status ENUM('active', 'suspended') NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email),
    KEY idx_users_role_status (role, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE categories (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NULL,
    name VARCHAR(100) NOT NULL,
    type ENUM('income', 'expense') NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_categories_user_type (user_id, type),
    CONSTRAINT fk_categories_user
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE transactions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    category_id BIGINT UNSIGNED NOT NULL,
    type ENUM('income', 'expense') NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    description VARCHAR(255) NULL,
    transaction_date DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_transactions_user_date (user_id, transaction_date),
    KEY idx_transactions_user_type_date (user_id, type, transaction_date),
    KEY idx_transactions_category (category_id),
    CONSTRAINT chk_transactions_amount_positive CHECK (amount > 0),
    CONSTRAINT fk_transactions_user
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_transactions_category
        FOREIGN KEY (category_id) REFERENCES categories (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE budgets (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    category_id BIGINT UNSIGNED NOT NULL,
    amount_limit DECIMAL(15,2) NOT NULL,
    month TINYINT UNSIGNED NOT NULL,
    year SMALLINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_budgets_user_category_period (user_id, category_id, month, year),
    KEY idx_budgets_user_period (user_id, year, month),
    KEY idx_budgets_category (category_id),
    CONSTRAINT chk_budgets_limit_non_negative CHECK (amount_limit >= 0),
    CONSTRAINT chk_budgets_month_range CHECK (month BETWEEN 1 AND 12),
    CONSTRAINT chk_budgets_year_min CHECK (year >= 2000),
    CONSTRAINT fk_budgets_user
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT fk_budgets_category
        FOREIGN KEY (category_id) REFERENCES categories (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```