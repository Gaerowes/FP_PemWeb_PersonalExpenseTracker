# Database Schema & ERD

## 1. ERD

```mermaid
erDiagram
    USERS ||--o{ CATEGORIES : "creates"
    USERS ||--o{ TRANSACTIONS : "records"
    USERS ||--o{ BUDGETS : "sets"
    CATEGORIES ||--o{ TRANSACTIONS : "categorizes"
    CATEGORIES ||--o{ BUDGETS : "limits"

    USERS {
        bigint_unsigned id PK
        varchar full_name
        varchar email UK
        varchar password_hash
        timestamp created_at
        timestamp updated_at
    }

    CATEGORIES {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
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

---

## 2. Table Specifications & Design Notes

### 2.1 `users`
Stores registered accounts for authentication and ownership of personal financial records.
- `id`: Auto-incrementing primary key (`BIGINT UNSIGNED`).
- `full_name`: Display name (`VARCHAR(100)`, `NOT NULL`).
- `email`: Unique login identifier (`VARCHAR(150)`, `NOT NULL`, `UNIQUE`).
- `password_hash`: Hashed password string (`VARCHAR(255)`, `NOT NULL`).
- `created_at` / `updated_at`: Automatic audit timestamps (`DEFAULT CURRENT_TIMESTAMP` and `ON UPDATE CURRENT_TIMESTAMP`).

### 2.2 `categories`
Supports both shared system default categories (`user_id IS NULL`, `is_default = TRUE`) and user-owned custom categories (`user_id IS NOT NULL`, `is_default = FALSE`).
- `type`: `ENUM('income', 'expense') NOT NULL`.
- **Foreign Key (`fk_categories_user`):** References `users(id)` with `ON DELETE CASCADE` (so when a user is deleted, their custom categories are removed; system categories with `NULL` `user_id` remain untouched).
- **Indexing:** Index on `(user_id, type)` for fast lookup of available categories per user and transaction type.

### 2.3 `transactions`
Records individual income and expense entries in IDR for v1.
- `type`: `ENUM('income', 'expense') NOT NULL`.
- `amount`: `DECIMAL(15,2) NOT NULL` (with a `CHECK (amount > 0)` constraint in MySQL 8.0.16+).
- `transaction_date`: `DATE NOT NULL` (supports filtering and analytics by day, month, and year).
- **Foreign Keys:**
  - `fk_transactions_user` $\rightarrow$ `users(id)` (`ON DELETE CASCADE`).
  - `fk_transactions_category` $\rightarrow$ `categories(id)` (`ON DELETE RESTRICT` to prevent accidentally wiping out historical transaction categorization; application logic should block deleting in-use custom categories or reassign them first).
- **Indexing:** Composite index on `(user_id, transaction_date)` and `(user_id, type, transaction_date)` to speed up monthly summaries, spending breakdowns, and analytics queries.

### 2.4 `budgets`
Defines monthly spending caps per user, category, month, and year.
- `amount_limit`: `DECIMAL(15,2) NOT NULL` (`CHECK (amount_limit >= 0)`).
- `month`: `TINYINT UNSIGNED NOT NULL` (`CHECK (month BETWEEN 1 AND 12)`).
- `year`: `SMALLINT UNSIGNED NOT NULL` (`CHECK (year >= 2000)`).
- **Uniqueness:** A unique key on `(user_id, category_id, month, year)` prevents duplicate budget entries for the same category in the same month/year.
- **Foreign Keys:**
  - `fk_budgets_user` $\rightarrow$ `users(id)` (`ON DELETE CASCADE`).
  - `fk_budgets_category` $\rightarrow$ `categories(id)` (`ON DELETE RESTRICT`).

---

## 3. Draft MySQL DDL

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    full_name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email)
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

---