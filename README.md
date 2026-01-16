# Financial Dashboard

A terminal-based (TUI) financial dashboard for managing and visualizing your asset portfolio. Built with Go and tview.

## Features

- **Asset Management via TOML**: Configure your assets in a simple TOML file that can be edited while the app is running
- **Encrypted Data at Rest**: User data is encrypted using AES-256-GCM with PBKDF2 key derivation
- **Real-time Price Updates**: Automatic price fetching for crypto and stock assets
- **Pie Charts**: Visual representations of portfolio allocation by Risk Level and Asset Name
- **Interactive Table View**: Browse assets with vim-like key bindings
- **Hot Reload**: Configuration changes are automatically detected and applied

## Installation

```bash
# Clone or download the project
cd financial-dashboard

# Build the application
go build -o dashboard ./cmd/dashboard/

# Or use the Makefile
make build
```

## Usage

### First Run

```bash
# Initialize with default configuration
./dashboard --init

# This creates assets.toml with sample assets
```

### Running the Dashboard

```bash
# Run with default config
./dashboard

# Run with custom config file
./dashboard --config /path/to/myassets.toml

# Run with custom password for encryption
./dashboard --password "your-secure-password"

# Or use environment variable
DASHBOARD_PASSWORD="your-secure-password" ./dashboard
```

### Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `--config` | Path to TOML configuration file | `assets.toml` |
| `--data` | Path to encrypted data file | `portfolio.enc` |
| `--password` | Encryption password | Uses env var or default |
| `--init` | Create default configuration | false |

## Key Bindings

### Navigation (Vim-style)
| Key | Action |
|-----|--------|
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `g` | Go to first row |
| `G` | Go to last row |
| `Ctrl+D` | Half page down |
| `Ctrl+U` | Half page up |
| `H` | Go to top of visible |
| `M` | Go to middle |
| `L` | Go to bottom of visible |

### Views
| Key | Action |
|-----|--------|
| `1` | Main dashboard view (charts + table) |
| `2` | Table-only view |
| `?` | Show help |
| `r` | Refresh data |
| `q` | Quit |

### Other
| Key | Action |
|-----|--------|
| `Enter` | View asset details |
| `Tab` | Switch between panels |
| `Esc` | Close modal/popup |

## Configuration

Edit `assets.toml` to add/modify/remove assets. Changes are detected automatically.

### Asset Fields

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Display name of the asset |
| `platform` | string | Exchange or platform where asset is held |
| `risk_level` | string | "Low", "Medium", or "High" |
| `classification` | string | "Crypto", "Stock", "Bond", "Cash", "RealEstate", "Other" |
| `opening_balance` | float | Initial investment value |
| `current_balance` | float | Current value of the asset |
| `amount` | float | Quantity of the asset held |
| `yield` | float | Percentage yield/return |
| `symbol` | string | Trading symbol for real-time prices (e.g., "BTC", "AAPL") |

### Example Configuration

```toml
[[assets]]
name = "Bitcoin"
platform = "Coinbase"
risk_level = "High"
classification = "Crypto"
opening_balance = 10000.00
current_balance = 12500.00
amount = 0.5
yield = 25.0
symbol = "BTC"

[[assets]]
name = "Apple Inc."
platform = "Fidelity"
risk_level = "Medium"
classification = "Stock"
opening_balance = 15000.00
current_balance = 18500.00
amount = 100
yield = 23.3
symbol = "AAPL"

[[assets]]
name = "Savings Account"
platform = "Chase"
risk_level = "Low"
classification = "Cash"
opening_balance = 10000.00
current_balance = 10450.00
amount = 10450.00
yield = 4.5
symbol = ""
```

## Security

- **Encryption**: Portfolio data is encrypted at rest using AES-256-GCM
- **Key Derivation**: PBKDF2 with SHA-256 and 100,000 iterations
- **Salt**: Unique random salt for each encryption operation
- **Config File**: The TOML config file is human-readable; encrypt your disk if needed

### Setting a Secure Password

```bash
# Option 1: Environment variable (recommended)
export DASHBOARD_PASSWORD="your-very-secure-password"
./dashboard

# Option 2: Command line (less secure - visible in process list)
./dashboard --password "your-very-secure-password"
```

## Architecture

```
financial-dashboard/
├── cmd/
│   └── dashboard/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── loader.go        # TOML configuration loader
│   ├── crypto/
│   │   └── encryption.go    # AES encryption/decryption
│   ├── models/
│   │   └── asset.go         # Data models
│   ├── prices/
│   │   └── fetcher.go       # Real-time price fetching
│   ├── ui/
│   │   ├── dashboard.go     # Main dashboard component
│   │   ├── piechart.go      # Pie chart widget
│   │   └── table.go         # Asset table with vim bindings
│   └── watcher/
│       └── watcher.go       # File system watcher for hot reload
├── assets.toml              # Configuration file (created on first run)
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Supported Real-time Prices

### Cryptocurrencies
BTC, ETH, SOL, ADA, DOT, DOGE, XRP, AVAX, MATIC, LINK

### Stocks (Simulated)
AAPL, MSFT, GOOGL, AMZN, TSLA, NVDA, META, JPM, V, JNJ

Note: Cryptocurrency prices are fetched from CoinGecko API. Stock prices are simulated for demo purposes. For production use, integrate with a proper stock price API.

## License

MIT License
# x
