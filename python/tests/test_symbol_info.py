from klondike.models import SymbolInfo


def test_option_symbol():
    s = SymbolInfo.from_dict({
        "symbol": "BTC/USD:BTC-261202-60000-C", "market": "option", "venues": ["deribit"], "lastTradeTs": 1,
        "option": {"underlying": "BTC", "quote": "USD", "settle": "BTC", "expiry": "2026-12-02", "strike": 60000,
                   "type": "call", "expiryTs": 1796198400000, "priceCurrency": "BTC", "contractSize": 1,
                   "greeks": {"ts": 5, "mark": 0.0123, "markIv": 0.6885, "delta": 0.42, "theta": -12.5, "openInterest": 340}},
    })
    assert s.option and s.option.strike == 60000.0 and s.option.type == "call"
    assert s.option.expiry_ts == 1796198400000 and s.option.price_currency == "BTC" and s.option.contract_size == 1.0
    assert s.option.greeks and s.option.greeks.delta == 0.42 and s.option.greeks.mark_iv == 0.6885
    assert s.option.greeks.theta == -12.5 and s.option.greeks.open_interest == 340.0
    assert s.prediction is None


def test_prediction_symbol():
    s = SymbolInfo.from_dict({
        "symbol": "KXBTCD-26DEC1117-T61999.99", "market": "prediction", "venues": ["kalshi"], "lastTradeTs": 1,
        "prediction": {"question": "Bitcoin above $62,000?", "outcome": "Yes", "otherOutcome": "No", "exclusive": False,
                       "close": 1796000000000, "takerFeeRate": 0.07, "makerFeeRate": 0},
    })
    assert s.prediction and s.prediction.outcome == "Yes" and s.prediction.taker_fee_rate == 0.07
    assert s.prediction.close == 1796000000000 and s.option is None


def test_plain_symbol():
    s = SymbolInfo.from_dict({"symbol": "BTC/USDT", "market": "spot"})
    assert s.option is None and s.prediction is None
