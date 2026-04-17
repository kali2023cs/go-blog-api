# 🚀 Go Blog API: Advanced Database Logic & Performance

Welcome to the **Go Blog API** project! This repository is a deep dive into advanced database relationship management and performance optimization using **Go**, **Gin**, and **MySQL**. You will learn how to structure complex data, solve performance bottlenecks like the N+1 problem, and implement professional indexing strategies.

---

## 🏗️ Integrated Technologies & Concepts

-   **GORM (ORM)**: The most popular Object-Relational Mapper for Go.
-   **One-to-Many (1:N)**: Linking a single User to multiple Posts.
-   **Many-to-Many (N:M)**: Linking Posts to Tags using a specialized pivot table.
-   **Eager Loading**: Fetching related data upfront in optimized batches.
-   **Lazy Loading / N+1 Problem**: Understanding why looping over queries kills performance.
-   **Indexing**: Using unique and composite indexes to speed up data retrieval.
-   **Normalization**: Structuring data to minimize redundancy and maintain integrity.

---

## 🔄 The Full Flow: Step-by-Step Logic

### 1. Model Definition (`models/models.go`)
-   **Relationships**: Uses GORM tags like `foreignKey` and `many2many` to define how tables talk to each other.
-   **Indexing**: Implements `uniqueIndex` on slugs and emails to ensure fast, constant-time lookups.

### 2. Loading Strategies (`repository/post_repository.go`)
-   **Efficient Approach**: Uses `.Preload()` to fetch everything in 4 queries using SQL `IN` clauses.
-   **Inefficient Approach**: Fetches IDs first, then fires off a new query for every single post (N+1), demonstrating why your app might get slow as it grows.

### 3. Database Seeding (`seed/seed.go`)
-   Automatically populates your MySQL instance with users, posts, and tags so you can test performance from day one.

### 4. API Handling (`handlers/post_handler.go`)
-   Exposes separate endpoints for "Efficient" vs "Inefficient" loading so you can monitor the difference in your terminal's SQL logs.

---

## 🎓 Go Backend Interview Questions & Answers

### 🟢 Level 1: Relationships
1.  **What is a Many-to-Many relationship, and how is it stored in SQL?**
    *   *Answer:* It's when multiple records in one table relate to multiple records in another. It requires a **Pivot (Join) Table** that stores the foreign keys of both parents.
2.  **How does GORM handle One-to-Many relationships?**
    *   *Answer:* By defining a slice of the child struct in the parent and using a `foreignKey` tag on the child struct.

### 🟡 Level 2: Performance (N+1)
3.  **What is the N+1 Query Problem?**
    *   *Answer:* It occurs when you fetch `1` parent record and then execute `N` separate queries to fetch the children for each parent. This results in `N+1` total queries.
4.  **How do you solve the N+1 problem in GORM?**
    *   *Answer:* Use **Eager Loading** via the `.Preload()` method, which fetches all related data in a few batch queries instead of one-by-one.
5.  **When should you use Lazy Loading?**
    *   *Answer:* When the related data is massive and rarely accessed, or when you want to avoid a massive memory footprint for data the user might not even see.

### 🔴 Level 3: Database Optimization
6.  **Why should you index a Foreign Key column?**
    *   *Answer:* Because databases frequently perform joins and filters based on foreign keys. Without an index, the DB must perform a "Full Table Scan" to find matching records.
7.  **What is the difference between Normalization and Denormalization?**
    *   *Answer:* Normalization organizes data to reduce redundancy (using multiple tables). Denormalization intentionally adds redundancy (e.g., storing a comment count on a post) to speed up read performance by avoiding expensive joins.
8.  **What is a Unique Index?**
    *   *Answer:* An index that enforces data integrity by ensuring no two rows have the same value in a specific column (like an email or a URL slug).

---

## 🛠️ Project Checklist
- [x] Configure MySQL with GORM and Godotenv.
- [x] Implement One-to-Many (User -> Post).
- [x] Implement Many-to-Many (Post <-> Tag).
- [x] Add Unique Indexes for Slugs and Emails.
- [x] Compare Eager Loading vs Lazy Loading logic.
- [x] Create seeder for automated testing.
- [x] Integrate Gin routes for performance benchmarking.
- [x] Document SQL logs observation strategy.
