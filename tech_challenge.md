# Go Developer Technical Assessment – Multiplayer Tic Tac Toe

## 📌 Overview
Your task is to build a **multiplayer Tic Tac Toe game server in Go**.  
This challenge is designed to evaluate your ability to:
- Write clean, maintainable, idiomatic Go code.
- Design APIs and simple client-server communication.
- Write tests for core business logic.

At the **minimum**, two clients should be able to connect to the server and play a game of Tic Tac Toe against each other.  
For more advanced candidates, there are **bonus objectives** to demonstrate deeper skills (matchmaking, ranking, persistence, etc.).

You are free to use any piece of technology you want. Just keep in mind to use Go as the programming language.   

---

## 🎯 Minimum Requirements

The minimum acceptable solution should:

1. **Game Flow**
   - Start the server.
   - Run the client application in **two different terminals**.
   - The two clients automatically connect to each other and start a game.
   - Players take turns making moves until one wins or the game ends in a draw.
   - The result (win/loss/draw) is displayed at the end.

2. **Game Logic**
   - Correctly enforce Tic Tac Toe rules:
     - 3x3 grid.
     - Alternate turns between players.
     - Prevent invalid moves (e.g., overwriting an occupied cell).
     - Detect win or draw states.

3. **Client–Server Communication**
   - Provide a way for clients to:
     - Send moves to the server.
     - Receive updates about the current game state.
   - Support multiple games running simultaneously (Bonus).

---

## ⭐ Bonus Objectives

These are optional but will help demonstrate your ability to go beyond the basics:

1. **Matchmaking**
   - Instead of hard-coding a 2-player start, implement a matchmaking system where players join a queue.
   - The server pairs two waiting players into a new game automatically.

2. **Ranking / Leaderboard**
   - Track player wins, losses, and draws.
   - Expose an endpoint or command to view the leaderboard.

3. **Persistence**
   - Store game state and player rankings in a database (SQLite, Postgres, etc.).
   - Allow game recovery if the server restarts.

4. **Real-Time Updates**
   - Instead of polling, you can use a pubsub broker, implement WebSockets or Server-Sent Events to push updates to clients.

5. **Deployment**
   - Provide a `Dockerfile` or `docker-compose.yml` to make running the solution straightforward.

---

## ✅ Evaluation Criteria
We will assess your submission based on:

- **Correctness**: Does the game enforce rules and play end-to-end?
- **API Design & Client UX**: Is the communication protocol clear and easy to use?
- **Code Quality**: Is the solution idiomatic, well-structured, and maintainable?
- **Testing**: Are there meaningful unit tests covering core game logic?
- **(Bonus)**: Implementation of matchmaking, ranking, persistence, real-time updates, or deployment.

---

## 📬 Submission
Please submit your solution as either:
- A link to a public GitHub/GitLab repository, or
- A `.zip` archive with your full project (excluding compiled binaries).

---

Good luck, and have fun building! 🎮
