package klondike

import "testing"

func TestParseOption(t *testing.T) {
	o, ok := ParseOption("BTC/USD:BTC-261202-60000-C")
	want := OptionContract{Underlying: "BTC", Quote: "USD", Settle: "BTC", Expiry: "2026-12-02", Strike: 60000, Type: "call"}
	if !ok || o != want {
		t.Fatalf("got %+v, %v", o, ok)
	}
	if o, ok = ParseOption("AVAX/USDC:USDC-261202-5.5-P"); !ok || o.Strike != 5.5 || o.Type != "put" {
		t.Fatalf("got %+v, %v", o, ok)
	}
	for _, s := range []string{"BTC/USDT", "BTC/USDT:USDT", "BTC/USD:BTC-261301-60000-C", "BTC/USD:BTC-261202-x-C"} {
		if _, ok := ParseOption(s); ok {
			t.Errorf("%s is not an option", s)
		}
	}
}
