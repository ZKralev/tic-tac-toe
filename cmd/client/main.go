package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	name := flag.String("name", "", "Player name (if empty, you will be prompted)")
	flag.Parse()

	client := &http.Client{}
	u := "http://localhost:8080/pair"

	player := strings.TrimSpace(*name)
	for player == "" {
		fmt.Print("Enter your name: ")
		r := bufio.NewReader(os.Stdin)
		line, _ := r.ReadString('\n')
		player = strings.TrimSpace(line)
	}

	parsed, err := url.Parse(u)
	if err != nil {
		log.Fatalf("parse URL: %v", err)
	}
	q := parsed.Query()
	q.Set("name", player)
	parsed.RawQuery = q.Encode()
	u = parsed.String()

	fmt.Println("Matching with an honorable opponent... or a snob")
	pairResp, err := pairWithPlayer(client, player, u)
	if err != nil {
		log.Fatalf("Failed to pair with player: %v", err)
	}

	game := GameState{
		PlayerSymbol: pairResp.PlayerSymbol,
		GameID:       pairResp.GameID,
	}

	if pairResp.GameID == "" {
		log.Fatalf("server did not return a game ID")
	}

	fmt.Printf("\n=== TIC TAC TOE ===\n")
	fmt.Printf("Game ID: %s\n", pairResp.GameID)
	fmt.Printf("You are playing as: %s\n\n", pairResp.PlayerSymbol)

	reader := bufio.NewReader(os.Stdin)

	wasMyTurn := false

	for {
		if err := game.FetchGameState(client); err != nil {
			log.Fatalf("failed to fetch game state: %v", err)
		}

		isMyTurn := game.CurrentPlayer == game.PlayerSymbol

		if isMyTurn || game.GameOver {
			if err := game.DisplayBoard(); err != nil {
				log.Fatalf("failed to display board: %v", err)
			}
		}

		if game.GameOver {
			if game.Winner != "" {
				if game.Winner == player {
					fmt.Println("\n Congratulations! You won! ")
				} else {
					fmt.Println("\n Game over! You lost!")
				}
			} else {
				fmt.Println("\n Game ended in a draw!")
			}
			break
		}

		if isMyTurn {
			if !wasMyTurn {
				fmt.Println("\n✅ Your turn!")
			}
			wasMyTurn = true
			move, err := getPlayerMove(reader)
			if err != nil {
				fmt.Printf("Error getting move: %v\n", err)
				continue
			}

			if err := submitMove(client, game.GameID, player, move); err != nil {
				fmt.Printf("Error submitting move: %v\n", err)
			} else {
				fmt.Println("Move submitted successfully!")
			}
		} else {
			if wasMyTurn {
				fmt.Println("\n Waiting for opponent's move...")
			}
			wasMyTurn = false
			time.Sleep(1 * time.Second)
		}
	}
}
