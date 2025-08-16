# RSSHub

A **CLI-based RSS feed aggregator** that fetches, parses, and stores articles from multiple RSS sources into a PostgreSQL database — powered by Go, concurrency, and Docker.

This tool is designed for anyone who wants to **centralize their news consumption** and fetch articles in parallel using a configurable worker pool.

---

## 🚀 Features

* **CLI commands** to manage RSS feeds and articles
* **Background fetcher** that runs on a configurable interval
* **Worker pool** for concurrent feed processing
* **PostgreSQL** storage for feeds and articles
* **Dynamic reconfiguration** of interval and workers without restart
* **Docker Compose** setup for local development

---

## 📚 Learning Goals

* Parsing XML and working with RSS feeds
* Building concurrent Go applications using goroutines and channels
* Implementing a worker pool pattern
* Storing and querying structured data in PostgreSQL
* Using Docker Compose for multi-service development

---

## 🛠 Project Structure

```
.
├── cmd/             # Main CLI entrypoint
├── internal/        # Core business logic
│   ├── adapter/     # Database adapters (PostgreSQL)
│   ├── config/      # Application configuration
│   └── service/     # Aggregator, feed, and article services
├── migrations/      # SQL schema migrations
├── docker-compose.yml
└── README.md
```

---

## ⚡ Quick Start

### 1. Clone and Configure

```sh
git clone https://platform.alem.school/git/ayzhunis/RSSHub.git
cd RSSHub
cp .env.example .env
```

Update `.env` with your PostgreSQL credentials and defaults.

---

### 2. Start Services

```sh
docker-compose up --build
```

This launches:

* **PostgreSQL** (port `5432`)
* **RSSHub CLI** (runs inside container)

---

### 3. Build the CLI

If running locally:

```sh
go build -o rsshub .
```

---

### 4. Run Commands

Add a feed:

```sh
./rsshub add --name "tech-crunch" --url "https://techcrunch.com/feed/"
```

Start background fetching:

```sh
./rsshub fetch
```

Change interval dynamically:

```sh
./rsshub set-interval 2m
```

Resize workers dynamically:

```sh
./rsshub set-workers 5
```

List feeds:

```sh
./rsshub list
```

View latest articles:

```sh
./rsshub articles --feed-name "tech-crunch" --num 5
```

---

## 🧠 How It Works

### 1. **Fetching & Parsing**

* Reads feed URLs from PostgreSQL
* Downloads RSS XML
* Parses into Go structs
* Saves new articles to the database

### 2. **Worker Pool**

* Feeds are split among workers
* Workers run in parallel to increase throughput
* Pool size adjustable at runtime

### 3. **Dynamic Configuration**

* Change fetch interval without restart
* Resize worker pool live
* Controlled via CLI commands

---

## 🗄 Database Schema

**Feeds Table**

| Field       | Type      | Description  |
| ----------- | --------- | ------------ |
| id          | UUID      | Primary key  |
| name        | TEXT      | Feed name    |
| url         | TEXT      | RSS feed URL |
| created_at  | TIMESTAMP | Added time   |
| updated_at  | TIMESTAMP | Last update  |

**Articles Table**

| Field         | Type      | Description           |
| ------------- | --------- | --------------------- |
| id            | UUID      | Primary key           |
| title         | TEXT      | Article title         |
| link          | TEXT      | Article URL           |
| description   | TEXT      | Summary               |
| published_at  | TIMESTAMP | Original publish time |
| feed_id       | UUID      | Foreign key to feeds  |

---

## 📦 Docker Compose

`docker-compose.yml` spins up:

* **PostgreSQL** database
* **RSSHub CLI** for local testing

---

## 👥 Contributors

* **Arsen**  
* **Ayanat**

---

## 🧩 Recommendations

* Start with one feed and expand
* Test with the provided RSS URLs
* Avoid hammering RSS sources — respect fetch intervals
* Keep migrations up to date

---

## 📄 License

MIT License – feel free to use and modify.

