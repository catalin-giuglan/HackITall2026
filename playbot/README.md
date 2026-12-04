# Playbot

One Go reference bot that bids in auctions, signs supplier contracts and sets prices automatically. Requires Go 1.22+.

1. Start the server and initialize/publish a game in **LOBBY**.
2. From the repository root, run:

   ```sh
   cd playbot
   go run ./cmd/bot --api-key alpha-key-0000000100000000000000
   ```

3. Wait until the team shows **connected (ready)** in the admin lobby, then start the auction.

The example uses the seeded local Team Alpha key and `http://localhost:8080`. For another server/team, use `--server https://YOUR_SERVER --api-key YOUR_TEAM_KEY`.

The bot exits when the game finishes. Press **Ctrl+C** to stop it early. To run several instances, use a separate terminal and team key for each.

The bot requests contracts of 20 ticks by default. For the local practice preset of 50 ticks, pass `--contract-dur 5` to match the server limit.

Add `--log-level debug` for detailed logs. The reference bot bids up to `--bid-multiplier` times its live balance (default `0.3`) and stops bidding at `--max-stores` confirmed stores (default `2`). Pricing uses `--price-margin` (default `1.2`) times the highest supplier list price for the product. Supply uses `--max-contracts` (up to `7` distinct suppliers per store by default) and `--contract-qty` (units per tick per contract). Show all options with:

```sh
go run ./cmd/bot --help
```
