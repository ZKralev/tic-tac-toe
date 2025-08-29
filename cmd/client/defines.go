package main

type Move struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type pairResponse struct {
	Message      string `json:"message,omitempty"`
	GameID       string `json:"game_id,omitempty"`
	PlayerSymbol string `json:"player_symbol,omitempty"`
	Player1      string `json:"player1,omitempty"`
	Player2      string `json:"player2,omitempty"`
}

type GameState struct {
	Board         [3][3]string `json:"board"`
	CurrentPlayer string       `json:"current_player"`
	PlayerSymbol  string       `json:"player_symbol"`
	GameOver      bool         `json:"game_over"`
	Winner        string       `json:"winner,omitempty"`
	GameID        string       `json:"game_id"`
}
