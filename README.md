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
├── cmd
│   └── RSSHub         # Entry point of CLI application
├── internal           # Application logic
│   ├── adapter        # Adapters to integrate with external systems
│   │   ├── cli        # CLI-related functionalities
│   │   ├── postgres   # Postgres database interaction layer
│   │   └── rss        # RSS-related integration
│   ├── app            # Core business logic and service layers of the application
│   │   ├── port       # Defines the "ports" or interfaces that the app exposes
│   │   └── service    # Contains the main business logic services that implement the defined interfaces
│   ├── config         # Configuration files and environment variable handling for the app.
│   └── models         # Defines the application models, e.g., Feed, Article, User, etc.
├── migrations         # SQL schema migrations
...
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
* **Migrate** (migrate every database scheme)
* **RSSHub CLI** (runs inside container)

---

### 3. Build the CLI

If running locally:

```sh
go build -o rsshub .
```

---

### 4. Run Commands

Start background fetching:

```sh
./rsshub fetch
```

Add a feeds (another terminal):

```sh
./rsshub add --name "Tech Crunch" --url "https://techcrunch.com/feed/"
./rsshub add --name "Hacker News" --url "https://news.ycombinator.com/rss"
./rsshub add --name "UN News" --url "https://news.un.org/feed/subscribe/ru/news/all/rss.xml"
./rsshub add --name "BBC News" --url "https://feeds.bbci.co.uk/news/world/rss.xml"
./rsshub add --name "Ars Technica" --url "http://feeds.arstechnica.com/arstechnica/index"
./rsshub add --name "The Verge" --url "https://www.theverge.com/rss/index.xml"
```

Change interval dynamically:

```sh
./rsshub set-interval --duration 2m
```

Resize workers dynamically:

```sh
./rsshub set-workers --count 5
```

Delete feeds:

```sh
./rsshub delete --name "Tech Crunch"
```

List feeds:

```sh
./rsshub list --num 3
```

View latest articles:

```sh
./rsshub articles --name "tech-crunch" --num 5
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
| created_at  | TIMESTAMPZ | Added time   |
| updated_at  | TIMESTAMPZ | Last update  |
| last_fetched_at | TIMESTAMPZ | last fetched| 

**Articles Table**

| Field         | Type      | Description           |
| ------------- | --------- | --------------------- |
| id            | UUID      | Primary key           |
| title         | TEXT      | Article title         |
| link          | TEXT      | Article URL           |
| description   | TEXT      | Summary               |
| published_at  | TIMESTAMPZ | Original publish time |
| feed_id       | UUID      | Foreign key to feeds  |

---

## 📦 Docker Compose

`docker-compose.yml` spins up:

* **PostgreSQL** database
* **Migrate** migration
* **RSSHub CLI** for local testing

---

## 👥 Contributors

* <a href="https://github.com/math-lover47">**Arsen**</a>  
* <a href="http://github.com/barcek2281">**Ayanat**</a>

---

## 🧩 Recommendations

* Start with one feed and expand
* Test with the provided RSS URLs
* Avoid hammering RSS sources — respect fetch intervals
* Keep migrations up to date

## 🧩 Future improvements

* Implement a Web API for external access 
* Add a Telegram bot to notify users about new articles

