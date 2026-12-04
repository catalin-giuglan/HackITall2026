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

The bot requests contracts of 5 ticks by default, matching the limit of the local practice preset. Use `--contract-dur` to set the duration for a game with different settings.

Add `--log-level debug` for detailed logs. Adjust bidding with `--bid-multiplier` (default `0.3`, the most the bot offers as a fraction of its balance) and `--max-stores` (default `2`), pricing with `--price-margin` (default `1.2`, applied to the most expensive supplier of the product), and supply with `--max-contracts` (default `7`, the number of different suppliers per store) and `--contract-qty` (units per tick from each supplier). Show all options with:

```sh
go run ./cmd/bot --help
```
