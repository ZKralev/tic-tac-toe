#!/usr/bin/env bash
set -euo pipefail

# Usage: ./scripts/start.sh [PLAYER1] [PLAYER2]

PLAYER1="${1:-}"
PLAYER2="${2:-}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed or not in PATH. Please install Go." >&2
  exit 1
fi

open_terminal() {
  local title="$1"
  local cmd="$2"
  local dir="$3"
  
  # Base command with title setting
  local base_cmd="cd '$dir' && echo -n $'\e]0;'"$title"$'\a' && $cmd; exec bash"
  
  if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" || "$OSTYPE" == "win32" ]]; then
    # Git Bash or Cygwin on Windows
    if command -v mintty &> /dev/null; then
      # Use mintty if available (Git Bash)
      mintty -t "$title" -h always -e bash -c "$base_cmd" &
    elif command -v cmd.exe &> /dev/null; then
      # Fallback to Windows Terminal or CMD
      cmd.exe /c "start \"$title\" bash -c \"$base_cmd\""
    else
      echo "No supported terminal found on Windows. Please use Git Bash or install Windows Terminal." >&2
      return 1
    fi
  elif [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    osascript <<-EOF
      tell application "Terminal"
        do script "$base_cmd"
        activate
      end tell
EOF
  elif command -v gnome-terminal &> /dev/null; then
    # GNOME
    gnome-terminal -- bash -c "$base_cmd"
  elif command -v konsole &> /dev/null; then
    # KDE
    konsole --new-tab -e bash -c "$base_cmd"
  elif command -v xterm &> /dev/null; then
    # XTerm
    xterm -title "$title" -e "bash -c '$base_cmd'" &
  else
    echo "No supported terminal found. Please install one of: Terminal (macOS), Windows Terminal, gnome-terminal, konsole, xterm" >&2
    return 1
  fi
}

echo "Starting server window..."
open_terminal "Tic-Tac-Toe Server" "go run ./cmd/server" "$REPO_ROOT"

sleep 2 

CLIENT1_CMD="go run ./cmd/client"
if [ -n "$PLAYER1" ]; then
  CLIENT1_CMD="$CLIENT1_CMD -name \"$PLAYER1\""
fi

CLIENT2_CMD="go run ./cmd/client"
if [ -n "$PLAYER2" ]; then
  CLIENT2_CMD="$CLIENT2_CMD -name \"$PLAYER2\""
fi

echo "Starting Player 1 window..."
open_terminal "Player 1" "$CLIENT1_CMD" "$REPO_ROOT"

echo "Starting Player 2 window..."
open_terminal "Player 2" "$CLIENT2_CMD" "$REPO_ROOT"

echo -e "\nLaunched server, Player 1, and Player 2 windows."
