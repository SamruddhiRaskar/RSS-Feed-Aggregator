# RSS Feed Aggregator CLI

A command-line RSS Feed Aggregator built with **Go** that allows users to register, manage RSS feeds, follow their favorite sources, automatically fetch the latest articles, and browse posts from the terminal.

## Features

* 👤 User Registration
* 🔐 User Login
* 📡 Add RSS Feeds
* ❤️ Follow & Unfollow Feeds
* 📋 View Followed Feeds
* 🔄 Automatic RSS Feed Scraping
* 📰 Browse Latest Posts
* 🗄️ PostgreSQL Database Integration
* 🚀 Goose Database Migrations
* ⚡ SQLC for Type-Safe Database Queries
* 🧩 Middleware for Authentication

## Tech Stack

* Go (Golang)
* PostgreSQL
* SQLC
* Goose Migrations
* RSS (XML)
* Git & GitHub

## Project Structure

```
.
├── internal/
│   ├── config/
│   └── database/
├── sql/
│   ├── queries/
│   └── schema/
├── handlers_*.go
├── middleware_logged_in.go
├── rss.go
├── scrape.go
├── main.go
└── sqlc.yaml
```

## Commands

```bash
gator register <username>
gator login <username>
gator users
gator addfeed "<feed_name>" "<feed_url>"
gator feeds
gator follow "<feed_url>"
gator following
gator unfollow "<feed_url>"
gator agg
gator browse
gator reset
```

## Concepts Learned

* Command Line Interface (CLI) Development
* PostgreSQL Database Design
* Database Migrations using Goose
* SQLC Code Generation
* Middleware Design Pattern
* HTTP Requests
* XML Parsing
* RSS Feed Processing
* Configuration Management
* Context Package
* Error Handling
* Git & GitHub Workflow

## Learning Outcome

This project helped me understand how backend applications are structured using Go. I learned how to build a complete CLI application, interact with PostgreSQL, manage database migrations, generate type-safe database code using SQLC, consume RSS feeds over HTTP, parse XML, and organize a Go project using clean architecture principles.
