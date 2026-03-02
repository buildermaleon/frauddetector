# FraudDetector 🔒

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Real-time fraud detection for payment transactions**

</div>

## Overview

FraudDetector analyzes transactions in real-time using rule-based detection and ML models. Identifies suspicious patterns and blocks fraudulent activity.

## Features

| Feature | Description |
|---------|-------------|
| ⚡ **Real-time** | Sub-millisecond analysis |
| 📊 **Risk Scoring** | 0-100 risk score |
| 🚫 **Auto-Block** | Decline high-risk transactions |
| 🌍 **Geo Analysis** | Location risk assessment |
| 🔔 **Alerts** | Real-time notifications |

## Installation

```bash
go install github.com/buildermaleon/frauddetector@latest
```

## Quick Start

```bash
# Analyze single transaction
frauddetector -a 5000 -m "online casino" -l RU

# Start API server
frauddetector --mode serve
```

## Usage

```
Flags:
  -a, --amount float      Transaction amount
  -c, --card string       Card number
  -m, --merchant string    Merchant name
  -l, --location string   Transaction location (country code)
  -d, --mode string       Mode: check, serve
```

## Risk Rules

| Rule | Score | Description |
|------|-------|-------------|
| HIGH_AMOUNT | 30+ | Amount > $1,000 |
| UNUSUAL_LOCATION | 25 | High-risk country |
| RAPID_TRANSACTIONS | 20 | Multiple in short time |
| FOREIGN_TRANSACTION | 15 | Cross-border |
| HIGH_RISK_MERCHANT | 20 | Gambling, crypto, etc. |

## Example Output

```
🔒 FraudDetector v1.0.0

📋 Transaction Analysis:
   ID: TX1772449189
   Amount: $5000.00
   Card: ****-****-****-8998
   Merchant: online casino
   Location: RU

📊 Risk Assessment:
   Risk Score: 55.0/100
   Risk Level: MEDIUM

⚠️  Risk Factors:
   - High amount transaction
   - High risk location: RU

✅ Decision: REVIEW
```

## Risk Levels

| Level | Score | Action |
|-------|-------|--------|
| 🟢 LOW | 0-49 | APPROVE |
| 🟡 MEDIUM | 50-74 | REVIEW |
| 🔴 HIGH | 75-100 | DECLINE |

## API Server

```bash
# Start server
frauddetector --mode serve

# API endpoints:
# POST /detect - Analyze transaction
# GET  /health - Health check
```

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
