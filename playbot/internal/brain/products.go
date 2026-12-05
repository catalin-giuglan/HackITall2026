package brain

import (
	"math"

	"github.com/hackathon/playbot/internal/client"
)

// Mărfurile vândute de foraje și alegerea dintre ele.

// sku este o marfă: categorie și calitate.
type sku struct{ category, tier string }

func skuOf(s client.Supplier) sku { return sku{s.ProductCategory, s.QualityTier} }

// skus întoarce mărfurile diferite, în ordinea forajelor.
func skus(suppliers []client.Supplier) []sku {
	var all []sku
	seen := make(map[sku]bool)
	for _, s := range suppliers {
		if !seen[skuOf(s)] {
			seen[skuOf(s)] = true
			all = append(all, skuOf(s))
		}
	}
	return all
}

// suppliersOf întoarce forajele care vând marfa k.
func suppliersOf(suppliers []client.Supplier, k sku) []client.Supplier {
	var same []client.Supplier
	for _, s := range suppliers {
		if skuOf(s) == k {
			same = append(same, s)
		}
	}
	return same
}

// cheapest întoarce cel mai ieftin foraj; lista nu are voie să fie goală.
func cheapest(suppliers []client.Supplier) client.Supplier {
	best := suppliers[0]
	for _, s := range suppliers {
		if s.PricePerUnit < best.PricePerUnit {
			best = s
		}
	}
	return best
}

// emptyShelfPrice e prețul la care nu cumpără nimeni.
func emptyShelfPrice(suppliers []client.Supplier, k sku) int64 {
	return int64(math.Ceil(ReservationPrice(suppliersOf(suppliers, k))))
}
