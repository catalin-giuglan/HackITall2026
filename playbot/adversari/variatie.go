package main

import "math/rand/v2"

// Variația aleatoare a adversarilor. Fără ea, două copii ale aceluiași profil
// oferă exact aceleași sume și două meciuri seamănă între ele.
//
// Totul se trage din (seed, numărul adversarului, numărul rundei): cu același
// --seed fiecare adversar are iar aceeași „personalitate”. Meciul întreg nu se
// repetă identic, pentru că ordinea rundelor o alege serverul.

// roundVariation este cât diferă o rundă de alta la același adversar.
const roundVariation = 0.4 // din variația dintre adversari

// factor întoarce un număr între 1−v și 1+v.
func factor(rng *rand.Rand, v float64) float64 { return 1 + v*(2*rng.Float64()-1) }

func random(seed uint64, bot, stream int) *rand.Rand {
	return rand.New(rand.NewPCG(seed, uint64(bot)<<32|uint64(stream)))
}

// vary dă unui adversar propriile valori, în jurul celor din profil. v = 0 lasă
// profilul neschimbat.
func vary(p Profile, v float64, seed uint64, bot int) Profile {
	if v <= 0 {
		return p
	}
	rng := random(seed, bot, 0)
	p.Auction.Fraction = min(1, p.Auction.Fraction*factor(rng, v))
	p.Auction.SecondsBefore *= factor(rng, v) // 0 rămâne „imediat”
	if p.Auction.WaitRounds > 0 {
		p.Auction.WaitRounds = max(1, int(float64(p.Auction.WaitRounds)*factor(rng, v)+0.5))
	}
	p.Price.Markup *= factor(rng, v/3) // prețul variază mai puțin, să nu iasă în pierdere
	p.Supply.UnitsPerTick = max(1, int(float64(p.Supply.UnitsPerTick)*factor(rng, v)+0.5))
	// Tras ultimul, ca profilurile fără lunetă să iasă ca înainte.
	if p.Auction.SnipeMs > 0 {
		p.Auction.SnipeMs = max(200, min(500, int(float64(p.Auction.SnipeMs)*factor(rng, v)+0.5)))
	}
	return p
}

// varyRound schimbă puțin limita și momentul ofertei de la o rundă la alta.
func varyRound(a AuctionProfile, v float64, seed uint64, bot, round int) AuctionProfile {
	if v <= 0 {
		return a
	}
	rng := random(seed, bot, round)
	a.Fraction = min(1, a.Fraction*factor(rng, v*roundVariation))
	a.SecondsBefore *= factor(rng, v*roundVariation)
	return a
}
