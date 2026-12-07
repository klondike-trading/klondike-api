package klondike

import (
	"strconv"
	"strings"
	"time"
)

// Side is the aggressor (taker) side of a trade.
type Side string

const (
	Buy         Side = "buy"
	Sell        Side = "sell"
	UnknownSide Side = "unknown"
)

// Trade is one trade of a venue. Ts is the exchange time in milliseconds
// (receive time when the venue gives none); Qty is in the base currency, in
// USD for inverse perpetuals.
type Trade struct {
	Ts    int64   `json:"ts"`
	Venue string  `json:"venue"`
	Price float64 `json:"price"`
	Qty   float64 `json:"qty"`
	Side  Side    `json:"side"`
}

// Trades are trades of one symbol, oldest first.
type Trades struct {
	Symbol string  `json:"symbol"`
	Trades []Trade `json:"trades"`
}

// SymbolInfo is a symbol the API received trades for recently.
type SymbolInfo struct {
	Symbol      string          `json:"symbol"`
	Market      string          `json:"market"` // spot, perp, option or prediction
	Venues      []string        `json:"venues"`
	LastTradeTs int64           `json:"lastTradeTs"`
	Option      *OptionContract `json:"option,omitempty"`     // options only
	Prediction  *Prediction     `json:"prediction,omitempty"` // prediction markets only
}

// Prediction holds the terms of a prediction market: a binary market quoted on
// its first outcome (Outcome), whose prices are probabilities between 0 and 1.
// A share pays 1 unit of the settle currency when the outcome happens.
type Prediction struct {
	MarketID     string  `json:"marketId,omitempty"` // venue id of the market (Polymarket conditionId, Kalshi ticker)
	Question     string  `json:"question"`
	Outcome      string  `json:"outcome"`                // label of the quoted outcome (Yes, a team)
	OtherOutcome string  `json:"otherOutcome,omitempty"` // label of the mirror outcome (No)
	EventID      string  `json:"eventId,omitempty"`
	EventTitle   string  `json:"eventTitle,omitempty"`
	Exclusive    bool    `json:"exclusive"` // the markets of the event are mutually exclusive
	Category     string  `json:"category,omitempty"`
	Close        int64   `json:"close,omitempty"` // scheduled end of trading, ms, 0 unknown
	FeeType      string  `json:"feeType,omitempty"`
	TakerFeeRate float64 `json:"takerFeeRate"` // fee = shares x rate x p x (1 - p), in the settle currency
	MakerFeeRate float64 `json:"makerFeeRate"`
	Result       string  `json:"result,omitempty"` // winning outcome once resolved
}

// OptionContract is the contract of an option symbol (BTC/USD:BTC-261202-60000-C).
type OptionContract struct {
	Underlying string  `json:"underlying"` // BTC
	Quote      string  `json:"quote"`      // USD
	Settle     string  `json:"settle"`     // BTC
	Expiry     string  `json:"expiry"`     // 2026-12-02 (UTC date)
	Strike     float64 `json:"strike"`
	Type       string  `json:"type"` // call or put

	// From the reference data of the venue, when it is known.
	ExpiryTs      int64   `json:"expiryTs,omitempty"`      // exact expiry, ms
	PriceCurrency string  `json:"priceCurrency,omitempty"` // currency of the prices (BTC for BTC/USD:BTC)
	ContractSize  float64 `json:"contractSize,omitempty"`  // base units per contract

	Greeks *Greeks `json:"greeks,omitempty"` // the latest mark, implied volatilities and greeks
}

// Greeks is the latest mark, implied volatilities (fractions: 0.6885 is 68.85 %)
// and greeks of an option, as the venue computes them; 0 when unknown. The
// greeks are Black-Scholes greeks on the underlying: delta per unit of
// underlying, gamma per unit of underlying price, vega per volatility point
// (0.01), theta per calendar day, rho per rate point (0.01).
type Greeks struct {
	Ts              int64   `json:"ts"`   // ms
	Mark            float64 `json:"mark"` // premium, in the price currency of the option
	UnderlyingPrice float64 `json:"underlyingPrice"`
	IndexPrice      float64 `json:"indexPrice"`
	MarkIV          float64 `json:"markIv"`
	BidIV           float64 `json:"bidIv"`
	AskIV           float64 `json:"askIv"`
	Delta           float64 `json:"delta"`
	Gamma           float64 `json:"gamma"`
	Vega            float64 `json:"vega"`
	Theta           float64 `json:"theta"`
	Rho             float64 `json:"rho"`
	OpenInterest    float64 `json:"openInterest"` // base units
}

// ParseOption reads the contract out of an option symbol, ok false when the
// symbol is not one.
func ParseOption(symbol string) (OptionContract, bool) {
	colon := strings.IndexByte(symbol, ':')
	slash := strings.IndexByte(symbol, '/')
	if colon < 0 || slash < 0 || slash > colon {
		return OptionContract{}, false
	}
	p := strings.Split(symbol[colon+1:], "-")
	n := len(p)
	if n != 4 || (p[3] != "C" && p[3] != "P") || len(p[1]) != 6 {
		return OptionContract{}, false
	}
	day, err := time.Parse("060102", p[1])
	if err != nil {
		return OptionContract{}, false
	}
	strike, err := strconv.ParseFloat(p[2], 64)
	if err != nil {
		return OptionContract{}, false
	}
	o := OptionContract{Underlying: symbol[:slash], Quote: symbol[slash+1 : colon], Settle: p[0], Expiry: day.Format("2006-01-02"), Strike: strike, Type: "call"}
	if p[3] == "P" {
		o.Type = "put"
	}
	return o, true
}

// VenueQuote is the best bid and ask of one venue, nil when the venue has none.
type VenueQuote struct {
	Venue  string   `json:"venue"`
	Ts     *int64   `json:"ts"`
	Bid    *float64 `json:"bid"`
	BidQty *float64 `json:"bidQty"`
	Ask    *float64 `json:"ask"`
	AskQty *float64 `json:"askQty"`
}

// Level is a level of the merged book with the venue it comes from.
type Level struct {
	Price float64 `json:"price"`
	Qty   float64 `json:"qty"`
	Venue string  `json:"venue"`
}

// Orderbook is the merged order book of a symbol: the best bid and ask of
// every venue and the first levels of each side, best first.
type Orderbook struct {
	Symbol string       `json:"symbol"`
	Ts     int64        `json:"ts"`
	Venues []VenueQuote `json:"venues"`
	Bids   []Level      `json:"bids"`
	Asks   []Level      `json:"asks"`
}

// Overview is the market overview: the pairs followed permanently, what an
// order costs on the merged book and on the best single venue, crosses
// between venues, venues setting the price, implied prices.
type Overview struct {
	Ts            int64    `json:"ts"`
	WindowsFromTs int64    `json:"windowsFromTs"` // oldest minute of the 1 h counters
	Feeds         Feeds    `json:"feeds"`
	Pairs         []Pair   `json:"pairs"`
	Leaders       []Leader `json:"leaders"`
	Implied       Implied  `json:"implied"`
	Paths         []Path   `json:"paths"`
}

// Feeds is the health of the market data.
type Feeds struct {
	Venues      int     `json:"venues"` // with at least one live book
	VenuesKnown int     `json:"venuesKnown"`
	BooksLive   int     `json:"booksLive"`
	LagMsP50    float64 `json:"lagMsP50"`
}

// Pair is a pair of the overview. Amounts are in USD, costs in bps of the
// consolidated mid.
type Pair struct {
	Symbol              string   `json:"symbol"`
	Base                string   `json:"base"`
	Quote               string   `json:"quote"`  // USDT, USDT:USDT...
	Market              string   `json:"market"` // spot or perp (the overview does not cover options or prediction markets)
	Status              string   `json:"status"` // ok, warn, alert or down: data quality only
	Reasons             []string `json:"reasons,omitempty"`
	Exchanges           int      `json:"exchanges"`
	Live                int      `json:"live"`
	Mid                 float64  `json:"mid"`
	Volume1hUsd         float64  `json:"volume1hUsd"`
	VolumeTopExchange   string   `json:"volumeTopExchange"`
	VolumeTopShare      float64  `json:"volumeTopShare"`
	Depth10Usd          float64  `json:"depth10Usd"`          // bid + ask within ±10 bps of the mid
	Depth10PartialShare *float64 `json:"depth10PartialShare"` // share from books stopping before ±10 bps: a lower bound
	Imbalance           float64  `json:"imbalance"`           // (bid − ask) / (bid + ask) within ±50 bps
	Impact              []Impact `json:"impact"`
	Crosses1h           int      `json:"crosses1h"`         // crosses between venues, transient ones included
	CrossesPositive1h   int      `json:"crossesPositive1h"` // episodes net positive after taker fees
	MaxNetBps1h         *float64 `json:"maxNetBps1h"`
	BasisBps            *float64 `json:"basisBps"` // perps: (mid perp − mid spot) / mid spot
}

// Impact is the cost of a market order of NotionalUsd, taker fees included,
// on the merged book and on the best single venue. A cost is nil when the
// book cannot fill the order; the filled fraction then says how much it can.
type Impact struct {
	NotionalUsd            float64  `json:"notionalUsd"`
	BuyAllInBps            *float64 `json:"buyAllInBps"`
	SellAllInBps           *float64 `json:"sellAllInBps"`
	BuyFilled              float64  `json:"buyFilled"`
	SellFilled             float64  `json:"sellFilled"`
	BuyVenues              int      `json:"buyVenues"`
	SellVenues             int      `json:"sellVenues"`
	BestSingleBuyAllInBps  *float64 `json:"bestSingleBuyAllInBps"`
	BestSingleSellAllInBps *float64 `json:"bestSingleSellAllInBps"`
	BestSingleBuyExchange  string   `json:"bestSingleBuyExchange"`
	BestSingleSellExchange string   `json:"bestSingleSellExchange"`
}

// Leader is the share of the time a venue holds the best consolidated bid or
// ask; ties split the time, so that the shares sum to 1.
type Leader struct {
	Exchange string  `json:"exchange"`
	Share    float64 `json:"share"`
}

type Implied struct {
	Pegs      []Peg       `json:"pegs"`
	FX        []ImpliedFX `json:"fx"`
	Triangles []Triangle  `json:"triangles"`
}

// Peg is a stablecoin pair: its consolidated mid in bps from 1.
type Peg struct {
	Symbol         string  `json:"symbol"`
	Bps            float64 `json:"bps"`
	VenueSpreadBps float64 `json:"venueSpreadBps"` // highest minus lowest venue mid
	Venues         int     `json:"venues"`
}

// ImpliedFX is the rate of a fiat currency in USD implied by crypto pairs,
// against the direct pair when there is one.
type ImpliedFX struct {
	Ccy     string   `json:"ccy"`
	Implied float64  `json:"implied"`
	Direct  *float64 `json:"direct"`
	DevBps  *float64 `json:"devBps"`
}

// Triangle is the best of the two cycles through a cross pair and USDT, net
// of the taker fees of its three legs.
type Triangle struct {
	Cross      string  `json:"cross"`
	Cycle      string  `json:"cycle"`
	BestNetBps float64 `json:"bestNetBps"`
}

// Path is the best conversion path, fees included; costs are against the
// consolidated mid of the direct pair.
type Path struct {
	Sell          string   `json:"sell"`
	Buy           string   `json:"buy"`
	Quantity      float64  `json:"quantity"`
	Tokens        []string `json:"tokens"`
	CostBps       float64  `json:"costBps"`
	DirectCostBps *float64 `json:"directCostBps"`
	Ts            int64    `json:"ts"`
}
