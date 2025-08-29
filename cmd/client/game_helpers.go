package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func submitMove(client *http.Client, gameID, player string, move Move) error {
	moveData, err := json.Marshal(move)
	if err != nil {
		return fmt.Errorf("error encoding move: %w", err)
	}

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf("http://localhost:8080/move?game_id=%s&player=%s", gameID, player),
		bytes.NewBuffer(moveData),
	)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending move: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func getPlayerMove(reader *bufio.Reader) (Move, error) {
	fmt.Println("\nEnter your move (row and column numbers 1-3, separated by space):")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	parts := strings.Fields(text)

	if len(parts) != 2 {
		return Move{}, fmt.Errorf("please enter exactly 2 numbers")
	}

	row, err1 := strconv.Atoi(parts[0])
	col, err2 := strconv.Atoi(parts[1])

	if err1 != nil || err2 != nil || row < 1 || row > 3 || col < 1 || col > 3 {
		return Move{}, fmt.Errorf("please enter valid row and column numbers (1-3)")
	}

	return Move{Row: row - 1, Column: col - 1}, nil
}

func pairWithPlayer(client *http.Client, player, u string) (*pairResponse, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		log.Fatalf("create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("read body: %v", err)
	}

	var pairResp pairResponse
	if err := json.Unmarshal(body, &pairResp); err != nil {
		log.Fatalf("parse response: %v", err)
	}

	return &pairResp, nil
}

func (g *GameState) FetchGameState(client *http.Client) error {
	u := fmt.Sprintf("http://localhost:8080/board?game_id=%s", url.QueryEscape(g.GameID))
	resp, err := client.Get(u)
	if err != nil {
		return fmt.Errorf("fetch board: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	var gameState GameState
	if err := json.NewDecoder(resp.Body).Decode(&gameState); err != nil {
		return fmt.Errorf("decode game state: %w", err)
	}

	g.Board = gameState.Board
	g.CurrentPlayer = gameState.CurrentPlayer
	g.GameOver = gameState.GameOver
	g.Winner = gameState.Winner

	return nil
}

func (g *GameState) DisplayBoard() error {
	fmt.Println("\nCurrent Board:")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			cell := g.Board[i][j]
			if cell == "" {
				fmt.Print(" - ")
			} else {
				fmt.Printf(" %s ", cell)
			}
			if j < 2 {
				fmt.Print("|")
			}
		}
		fmt.Println()
		if i < 2 {
			fmt.Println("-----------")
		}
	}
	fmt.Println()
	return nil
}
