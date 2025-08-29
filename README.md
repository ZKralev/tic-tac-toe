# Tic-Tac-Toe (Go, Multiplayer, CLI)

A simple multiplayer Tic-Tac-Toe built in Go with:
- HTTP server providing pairing and game state APIs
- Minimal CLI client for two human players
- Cross-platform start scripts (Windows/macOS/Linux)

This repo implements the technical brief in [tech_challenge.md](cci:7://file:///c:/Users/zkralev/Documents/GitHub/tic-tac-toe/tech_challenge.md:0:0-0:0).

## Project Structure
├───cmd
│   ├───client
│   └───server
├───internal
│   └───server
└───scripts


## Requirements

- Go (as declared in [go.mod]): 1.25.0 or newer
- An available port `:8080`

## Quick Start

The scripts open three terminals (server, Player 1, Player 2) and auto-pair the players.

- Windows (PowerShell):
```powershell
# Optional: pass player names
.\scripts\start.ps1 -Player1 "Alice" -Player2 "Bob"
# Or without names (you'll be prompted in each client)
.\scripts\start.ps1
```

- macOS/Linux (Bash):
```bash
# Optional: pass player names
./scripts/start.sh -Player1 "Alice" -Player2 "Bob"
# Or without names (you'll be prompted in each client)
./scripts/start.sh
```


## Manual Run

- Run the server:
```bash
go run cmd/server/main.go
```

- Run the clients:
```bash
go run cmd/client/main.go
```

- Run the client 2:
```bash
go run cmd/client/main.go
```

## How It Works
1. Server starts on :8080 (
cmd/server/main.go
 -> internal/server).
2. First client to call GET /pair?name=... waits (up to 60s).
3. Second client joins, the server creates a game and assigns symbols:
    - First player: X
    - Second player: O
4. Clients:
    - Poll current board via GET /board?game_id=...
    - Submit moves with POST /move?game_id=...&player=... and JSON body {"row":0-2,"column":0-2}

## API

GET `/health`
200 OK, body: ok

GET `/pair?name={playerName}`
Pairs with an opponent (or waits up to 60s).
200 OK, JSON:
json
{
  "message": "Game started",
  "game_id": "Alice-Bob",
  "player_symbol": "X",
  "player1": "Alice",
  "player2": "Bob"
}


GET `/board?game_id={id}`
200 OK, JSON:
json
{
  "board": [["X","",""],["","O",""],["","",""]],
  "current_player": "O",
  "players": {"Alice":"X","Bob":"O"},
  "game_over": false,
  "winner": ""
}

1. 400/404 on error

POST `/move?game_id={id}&player={name}`
Body:
json
{"row":0,"column":2}
1. 200 OK returns updated game state (same shape as /board)
2. 400 on invalid move or wrong turn
3. 404 if game not found

## Notes & Limitations

1. Game IDs are derived from the two player names (e.g., Alice-Bob).
2. In-memory state only (no persistence). Restarting the server clears games.
3. Simple matchmaking: one waiting player at a time; multiple games can exist concurrently based on distinct player-name pairs.

## Troubleshooting

1. Server doesn’t start:
    - Ensure port 8080 is free.
    - Verify Go is installed and `go` is on PATH.
    - Windows scripts blocked:
        - Run PowerShell as needed:
        powershell
        Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
        .\scripts\start.ps1
2. Clients don’t pair:
    - Start the server first.
    - Start two separate clients with different names.
  Pair endpoint waits up to 60 seconds for the second player.