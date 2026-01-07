# evmoney

A Go application that fetches your cryptocurrency wallet balances, calculates the total net worth, generates a dynamic wallpaper displaying it, and optionally decorates it with stars based on your wealth.


![evmoney](./example.png)

## Features

- Fetch wallet balances from multiple blockchain networks using CoinStats API.
- Calculate total net worth in USD.
- Generate a full-screen wallpaper with net worth text.
- Optional star rating system based on net worth.
- Automatically sets the generated image as Windows desktop wallpaper.
- Periodically updates wallpaper every 10 minutes.

## Requirements

- Go 1.20+
- Windows OS
- `.env` file with:

```env
API_KEY=your_coinstats_api_key
WALLET=your_wallet_address
```

## Installation

1. Clone the repository:

```bash
git clone https://github.com/typicalHuman/evmoney.git
cd evmoney
```

2. Install dependencies:

```bash
go mod tidy
```

3. Build and run:

```bash
go run main.go
```

The app will fetch your wallet balances, generate a wallpaper, and set it automatically. It will refresh every 10 minutes.
