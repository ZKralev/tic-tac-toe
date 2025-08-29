package server

import (
	"fmt"
	"log"
	"sync"
)

var (
	mu     sync.Mutex
	waiter *waitInfo
	games  = make(map[string]*Game)
)

type Move struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type Game struct {
	Board         [3][3]string      `json:"board"`
	CurrentPlayer string            `json:"current_player"`
	Players       map[string]string `json:"players"`
	GameOver      bool              `json:"game_over"`
	Winner        string            `json:"winner,omitempty"`
}

type pairResponse struct {
	Message      string `json:"message"`
	GameID       string `json:"game_id"`
	PlayerSymbol string `json:"player_symbol"`
	Player1      string `json:"player1"`
	Player2      string `json:"player2"`
}

func checkWin(board [3][3]string, player string) bool {
	for i := 0; i < 3; i++ {
		if (board[i][0] == player && board[i][1] == player && board[i][2] == player) ||
			(board[0][i] == player && board[1][i] == player && board[2][i] == player) {
			return true
		}
	}

	if (board[0][0] == player && board[1][1] == player && board[2][2] == player) ||
		(board[0][2] == player && board[1][1] == player && board[2][0] == player) {
		return true
	}

	return false
}

func isBoardFull(board [3][3]string) bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] == "" {
				return false
			}
		}
	}
	return true
}

func newGame(player1, player2 string) string {
	mu.Lock()
	defer mu.Unlock()

	gameID := fmt.Sprintf("%s-%s", player1, player2)
	games[gameID] = &Game{
		Board:         [3][3]string{},
		CurrentPlayer: "X",
		Players: map[string]string{
			player1: "X",
			player2: "O",
		},
		GameOver: false,
		Winner:   "",
	}
	log.Printf("New game created: %s (X: %s, O: %s)", gameID, player1, player2)
	return gameID
}
