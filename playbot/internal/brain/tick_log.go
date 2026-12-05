package brain

import (
	"encoding/csv"
	"strconv"

	"github.com/hackathon/playbot/internal/client"
)

// Fișierul CSV opțional (--log-file): o linie pe tick și avanpost, pentru analiză
// și pentru graficele din pitch.

func (r *Runner) startTickLog() {
	r.csv = csv.NewWriter(r.Config.Log)
	r.csv.Write([]string{"tick", "cash", "avanpost", "stoc", "vine", "pret", "reputatie", "M", "reducere", "factor"})
}

func (r *Runner) logTick(store client.StoreState, stock, incoming int, price int64, rating, maxDemand float64, state PriceState) {
	if r.csv == nil {
		return
	}
	number := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	r.csv.Write([]string{
		strconv.FormatInt(r.World.Tick, 10), strconv.FormatInt(r.World.Cash, 10), store.StoreName,
		strconv.Itoa(stock), strconv.Itoa(incoming), strconv.FormatInt(price, 10), number(rating),
		number(maxDemand), number(state.Discount), number(state.DemandFactor),
	})
	r.csv.Flush()
}
