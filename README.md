<div align="center">
  <h1>🐊 Gator</h1>
  <p><b>A blazing fast, command-line personal RSS feed aggregator built with Go.</b></p>
</div>

> Gator allows you to register users, subscribe to your favorite RSS feeds, fetch posts at a specified interval, and store everything in a relational database for easy access directly from your terminal.

---

## ✨ Technologies Used

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Postgres](https://img.shields.io/badge/postgres-%23316192.svg?style=for-the-badge&logo=postgresql&logoColor=white)

*   **[Go](https://go.dev/)**: The core programming language used to build the CLI application.
*   **[PostgreSQL](https://www.postgresql.org/)**: The relational database used to store users, feeds, and posts.
*   **[sqlc](https://sqlc.dev/)**: Used to generate type-safe Go code from SQL queries.
*   **`lib/pq`**: The Go Postgres driver.
*   **`google/uuid`**: Used for generating unique identifiers.

## 📋 Prerequisites

Before you begin, ensure you have the following installed on your system:

*   **Go** (1.20+ recommended) - [Download Here](https://go.dev/doc/install)
*   **PostgreSQL** - [Download Here](https://www.postgresql.org/download/)

## 🚀 Installation

You can easily install the `gator` CLI directly using `go install`:

```bash
go install github.com/sami-the-dev/gator@latest
```

*Alternatively, you can clone the repository and build it locally:*
```bash
git clone https://github.com/sami-the-dev/gator.git
cd gator
go install .
```

## ⚙️ Configuration

Before running the program, you need to set up the configuration file. Gator expects a `.gatorconfig.json` file in your home directory (`~/.gatorconfig.json`).

1. Create the `gator` database in your PostgreSQL instance.
2. Create `~/.gatorconfig.json` and add your database connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```
*(Make sure to replace `username` and `password` with your actual PostgreSQL credentials!)*

## 💻 Usage

Once installed and configured, you can start using the `gator` command. 

### 🔥 Available Commands

Here are a few commands to get you started:

| Command | Description |
| :--- | :--- |
| `gator register <username>` | 👤 Register a new user in the system. |
| `gator login <username>`    | 🔑 Log in as a specific user. |
| `gator addfeed <name> <url>`| 📡 Add a new RSS feed subscription. |
| `gator agg <time_interval>` | 🔄 Run the aggregator to fetch feeds (e.g., `gator agg 1m`). |
| `gator reset`               | ⚠️ Reset the database (*Caution: clears all data!*). |

Run `gator help` in your terminal to see a full list of commands and options.