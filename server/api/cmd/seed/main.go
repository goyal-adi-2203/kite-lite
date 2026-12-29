package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/db"
)

const (
	nseCurrency = "INR"
	usCurrency  = "USD"
)

type seedInstrument struct {
	exchange string
	symbol   string
	name     string
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := seed(ctx); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func seed(ctx context.Context) error {
	database, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer database.Close()

	if err := database.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	instruments := []seedInstrument{
		// NSE - 50 instruments
		{exchange: "NSE", symbol: "RELIANCE", name: "Reliance Industries Limited"},
		{exchange: "NSE", symbol: "TCS", name: "Tata Consultancy Services Limited"},
		{exchange: "NSE", symbol: "INFY", name: "Infosys Limited"},
		{exchange: "NSE", symbol: "HDFCBANK", name: "HDFC Bank Limited"},
		{exchange: "NSE", symbol: "ICICIBANK", name: "ICICI Bank Limited"},
		{exchange: "NSE", symbol: "BHARTIARTL", name: "Bharti Airtel Limited"},
		{exchange: "NSE", symbol: "SBIN", name: "State Bank of India"},
		{exchange: "NSE", symbol: "LICI", name: "Life Insurance Corporation of India"},
		{exchange: "NSE", symbol: "ITC", name: "ITC Limited"},
		{exchange: "NSE", symbol: "LT", name: "Larsen & Toubro Limited"},
		{exchange: "NSE", symbol: "AXISBANK", name: "Axis Bank Limited"},
		{exchange: "NSE", symbol: "KOTAKBANK", name: "Kotak Mahindra Bank Limited"},
		{exchange: "NSE", symbol: "BAJFINANCE", name: "Bajaj Finance Limited"},
		{exchange: "NSE", symbol: "BAJAJFINSV", name: "Bajaj Finserv Limited"},
		{exchange: "NSE", symbol: "MARUTI", name: "Maruti Suzuki India Limited"},
		{exchange: "NSE", symbol: "HINDUNILVR", name: "Hindustan Unilever Limited"},
		{exchange: "NSE", symbol: "HCLTECH", name: "HCL Technologies Limited"},
		{exchange: "NSE", symbol: "WIPRO", name: "Wipro Limited"},
		{exchange: "NSE", symbol: "ASIANPAINT", name: "Asian Paints Limited"},
		{exchange: "NSE", symbol: "SUNPHARMA", name: "Sun Pharmaceutical Industries Limited"},
		{exchange: "NSE", symbol: "TITAN", name: "Titan Company Limited"},
		{exchange: "NSE", symbol: "ULTRACEMCO", name: "UltraTech Cement Limited"},
		{exchange: "NSE", symbol: "NTPC", name: "NTPC Limited"},
		{exchange: "NSE", symbol: "POWERGRID", name: "Power Grid Corporation of India Limited"},
		{exchange: "NSE", symbol: "ONGC", name: "Oil & Natural Gas Corporation Limited"},
		{exchange: "NSE", symbol: "COALINDIA", name: "Coal India Limited"},
		{exchange: "NSE", symbol: "TATASTEEL", name: "Tata Steel Limited"},
		{exchange: "NSE", symbol: "M&M", name: "Mahindra & Mahindra Limited"},
		{exchange: "NSE", symbol: "ADANIENT", name: "Adani Enterprises Limited"},
		{exchange: "NSE", symbol: "ADANIPORTS", name: "Adani Ports and Special Economic Zone Limited"},
		{exchange: "NSE", symbol: "JSWSTEEL", name: "JSW Steel Limited"},
		{exchange: "NSE", symbol: "INDUSINDBK", name: "IndusInd Bank Limited"},
		{exchange: "NSE", symbol: "TECHM", name: "Tech Mahindra Limited"},
		{exchange: "NSE", symbol: "GRASIM", name: "Grasim Industries Limited"},
		{exchange: "NSE", symbol: "HEROMOTOCO", name: "Hero MotoCorp Limited"},
		{exchange: "NSE", symbol: "DRREDDY", name: "Dr. Reddy's Laboratories Limited"},
		{exchange: "NSE", symbol: "CIPLA", name: "Cipla Limited"},
		{exchange: "NSE", symbol: "BRITANNIA", name: "Britannia Industries Limited"},
		{exchange: "NSE", symbol: "NESTLEIND", name: "Nestle India Limited"},
		{exchange: "NSE", symbol: "EICHERMOT", name: "Eicher Motors Limited"},
		{exchange: "NSE", symbol: "DMART", name: "Avenue Supermarts Limited"},
		{exchange: "NSE", symbol: "DIVISLAB", name: "Divi's Laboratories Limited"},
		{exchange: "NSE", symbol: "APOLLOHOSP", name: "Apollo Hospitals Enterprise Limited"},
		{exchange: "NSE", symbol: "SBILIFE", name: "SBI Life Insurance Company Limited"},
		{exchange: "NSE", symbol: "ICICIPRULI", name: "ICICI Prudential Life Insurance Company Limited"},
		{exchange: "NSE", symbol: "HAL", name: "Hindustan Aeronautics Limited"},
		{exchange: "NSE", symbol: "TATAMOTORS", name: "Tata Motors Limited"},
		{exchange: "NSE", symbol: "PIDILITIND", name: "Pidilite Industries Limited"},
		{exchange: "NSE", symbol: "ADANIGREEN", name: "Adani Green Energy Limited"},
		{exchange: "NSE", symbol: "DLF", name: "DLF Limited"},

		// US - 50 instruments across NASDAQ and NYSE
		{exchange: "NASDAQ", symbol: "AAPL", name: "Apple Inc."},
		{exchange: "NASDAQ", symbol: "MSFT", name: "Microsoft Corporation"},
		{exchange: "NASDAQ", symbol: "GOOGL", name: "Alphabet Inc."},
		{exchange: "NASDAQ", symbol: "AMZN", name: "Amazon.com, Inc."},
		{exchange: "NASDAQ", symbol: "NVDA", name: "NVIDIA Corporation"},
		{exchange: "NASDAQ", symbol: "META", name: "Meta Platforms, Inc."},
		{exchange: "NASDAQ", symbol: "TSLA", name: "Tesla, Inc."},
		{exchange: "NASDAQ", symbol: "AVGO", name: "Broadcom Inc."},
		{exchange: "NASDAQ", symbol: "COST", name: "Costco Wholesale Corporation"},
		{exchange: "NASDAQ", symbol: "ADBE", name: "Adobe Inc."},
		{exchange: "NASDAQ", symbol: "AMD", name: "Advanced Micro Devices, Inc."},
		{exchange: "NASDAQ", symbol: "CSCO", name: "Cisco Systems, Inc."},
		{exchange: "NASDAQ", symbol: "INTC", name: "Intel Corporation"},
		{exchange: "NASDAQ", symbol: "PEP", name: "PepsiCo, Inc."},
		{exchange: "NASDAQ", symbol: "CMCSA", name: "Comcast Corporation"},
		{exchange: "NASDAQ", symbol: "TXN", name: "Texas Instruments Incorporated"},
		{exchange: "NASDAQ", symbol: "QCOM", name: "QUALCOMM Incorporated"},
		{exchange: "NASDAQ", symbol: "NFLX", name: "Netflix, Inc."},
		{exchange: "NASDAQ", symbol: "AMGN", name: "Amgen Inc."},
		{exchange: "NASDAQ", symbol: "HON", name: "Honeywell International Inc."},
		{exchange: "NASDAQ", symbol: "VRTX", name: "Vertex Pharmaceuticals Incorporated"},
		{exchange: "NASDAQ", symbol: "SBUX", name: "Starbucks Corporation"},
		{exchange: "NASDAQ", symbol: "INTU", name: "Intuit Inc."},
		{exchange: "NASDAQ", symbol: "ISRG", name: "Intuitive Surgical, Inc."},
		{exchange: "NASDAQ", symbol: "GILD", name: "Gilead Sciences, Inc."},
		{exchange: "NYSE", symbol: "JPM", name: "JPMorgan Chase & Co."},
		{exchange: "NYSE", symbol: "JNJ", name: "Johnson & Johnson"},
		{exchange: "NYSE", symbol: "WMT", name: "Walmart Inc."},
		{exchange: "NYSE", symbol: "XOM", name: "Exxon Mobil Corporation"},
		{exchange: "NYSE", symbol: "PG", name: "The Procter & Gamble Company"},
		{exchange: "NYSE", symbol: "UNH", name: "UnitedHealth Group Incorporated"},
		{exchange: "NYSE", symbol: "MA", name: "Mastercard Incorporated"},
		{exchange: "NYSE", symbol: "V", name: "Visa Inc."},
		{exchange: "NYSE", symbol: "HD", name: "The Home Depot, Inc."},
		{exchange: "NYSE", symbol: "CVX", name: "Chevron Corporation"},
		{exchange: "NYSE", symbol: "MRK", name: "Merck & Co., Inc."},
		{exchange: "NYSE", symbol: "ABBV", name: "AbbVie Inc."},
		{exchange: "NYSE", symbol: "LLY", name: "Eli Lilly and Company"},
		{exchange: "NYSE", symbol: "KO", name: "The Coca-Cola Company"},
		{exchange: "NYSE", symbol: "MCD", name: "McDonald's Corporation"},
		{exchange: "NYSE", symbol: "CAT", name: "Caterpillar Inc."},
		{exchange: "NYSE", symbol: "GE", name: "GE Aerospace"},
		{exchange: "NYSE", symbol: "IBM", name: "International Business Machines Corporation"},
		{exchange: "NYSE", symbol: "ORCL", name: "Oracle Corporation"},
		{exchange: "NYSE", symbol: "CRM", name: "Salesforce, Inc."},
		{exchange: "NYSE", symbol: "DIS", name: "The Walt Disney Company"},
		{exchange: "NYSE", symbol: "BAC", name: "Bank of America Corporation"},
		{exchange: "NYSE", symbol: "NEE", name: "NextEra Energy, Inc."},
		{exchange: "NYSE", symbol: "PM", name: "Philip Morris International Inc."},
		{exchange: "NYSE", symbol: "TMO", name: "Thermo Fisher Scientific Inc."},
	}

	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer transaction.Rollback()

	for _, instrument := range instruments {
		currency := nseCurrency
		if instrument.exchange != "NSE" {
			currency = usCurrency
		}
		if _, err := transaction.ExecContext(ctx, `
			INSERT INTO instruments (exchange, symbol, name, currency, status)
			VALUES (?, ?, ?, ?, 'ACTIVE')
			ON DUPLICATE KEY UPDATE
				name = VALUES(name),
				currency = VALUES(currency),
				status = 'ACTIVE'
		`, instrument.exchange, instrument.symbol, instrument.name, currency); err != nil {
			return fmt.Errorf("seed instrument %s/%s: %w", instrument.exchange, instrument.symbol, err)
		}
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	slog.Info("instrument seed applied",
		"instruments", len(instruments),
	)
	return nil
}
