package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type waitInfo struct {
	name   string
	ch     chan string
	gameID string
}

type Server struct {
	httpServer *http.Server
}

func New(addr string) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Tic-Tac-Toe server is running")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/pair", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing name", http.StatusBadRequest)
			return
		}

		mu.Lock()
		if waiter == nil {
			wi := &waitInfo{name: name, ch: make(chan string)}
			waiter = wi
			mu.Unlock()

			select {
			case opponent := <-wi.ch:
				log.Printf("Matched players: %s (X) and %s (O)", wi.name, opponent)
				gameID := newGame(wi.name, opponent)
				wi.gameID = gameID

				response := pairResponse{
					Message:      "Game started",
					GameID:       gameID,
					PlayerSymbol: "X",
					Player1:      wi.name,
					Player2:      opponent,
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			case <-time.After(60 * time.Second):
				mu.Lock()
				if waiter == wi {
					waiter = nil
				}
				mu.Unlock()
				http.Error(w, "timeout waiting for opponent", http.StatusRequestTimeout)
			}
			return
		}

		wi := waiter
		waiter = nil
		mu.Unlock()

		select {
		case wi.ch <- name:
			log.Printf("Matched players: %s (X) and %s (O)", wi.name, name)
			gameID := newGame(wi.name, name)
			wi.gameID = gameID

			response := pairResponse{
				Message:      "Game started",
				GameID:       gameID,
				PlayerSymbol: "O",
				Player1:      wi.name,
				Player2:      name,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		default:
			http.Error(w, "waiter gone", http.StatusGone)
		}
	})

	mux.HandleFunc("/move", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var move Move
		if err := json.NewDecoder(r.Body).Decode(&move); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		gameID := r.URL.Query().Get("game_id")
		if gameID == "" {
			http.Error(w, "game_id parameter is required", http.StatusBadRequest)
			return
		}

		playerName := r.URL.Query().Get("player")
		if playerName == "" {
			http.Error(w, "player parameter is required", http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		game, exists := games[gameID]
		if !exists {
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}

		if game.GameOver {
			http.Error(w, "game is already over", http.StatusBadRequest)
			return
		}

		if game.Players[playerName] != game.CurrentPlayer {
			http.Error(w, "not your turn", http.StatusBadRequest)
			return
		}

		if move.Row < 0 || move.Row >= 3 || move.Column < 0 || move.Column >= 3 {
			http.Error(w, "invalid move: out of bounds", http.StatusBadRequest)
			return
		}

		if game.Board[move.Row][move.Column] != "" {
			http.Error(w, "invalid move: cell already taken", http.StatusBadRequest)
			return
		}

		game.Board[move.Row][move.Column] = game.CurrentPlayer

		if checkWin(game.Board, game.CurrentPlayer) {
			game.GameOver = true
			game.Winner = playerName
		} else if isBoardFull(game.Board) {
			game.GameOver = true
		} else {
			if game.CurrentPlayer == "X" {
				game.CurrentPlayer = "O"
			} else {
				game.CurrentPlayer = "X"
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(game)
	})

	mux.HandleFunc("/board", func(w http.ResponseWriter, r *http.Request) {
		gameID := r.URL.Query().Get("game_id")
		if gameID == "" {
			http.Error(w, "game_id parameter is required", http.StatusBadRequest)
			return
		}

		mu.Lock()
		game, exists := games[gameID]
		mu.Unlock()

		if !exists {
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(game)
	})

	s := &http.Server{
		Addr:         addr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 70 * time.Second,
		IdleTimeout:  70 * time.Second,
	}
	return &Server{httpServer: s}
}

func Run(addr string) error {
	return New(addr).Start()
}

func (s *Server) Start() error {
	log.Printf("HTTP server listening on %s ...", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")
	return s.httpServer.Shutdown(ctx)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s from %s in %v", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
	})
}
