# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

TuDominoMono is a Dominican-style domino game implementation with two distinct operational modes:
1. **GUI Mode**: Full MonoGame-based graphical interface for playing dominoes (default)
2. **MCP Server Mode**: JSON-RPC HTTP server exposing game state and operations via API endpoints

The game implements traditional 4-player team dominoes (2v2 teams) with proper Dominican rules including the double-6 starting rule, passing mechanics, blocked game detection, and team scoring to 6 points.

## Build and Run Commands

```bash
# Build the project
dotnet build

# Run in GUI mode (default)
dotnet run

# Run as MCP server (headless, API-based)
dotnet run -- --mcp-server

# Run MCP server on custom port
dotnet run -- --mcp-server --port=3001

# Build for release
dotnet build -c Release

# Publish standalone executable
dotnet publish -c Release
```

## Architecture

### Dual-Mode Entry Point
The application's entry point (Program.cs:8-24) detects execution mode via command-line arguments:
- No args or non-MCP args: Launches `TuDominoGame` (MonoGame GUI)
- `--mcp-server` flag: Launches `McpServer` (HTTP JSON-RPC API)

### Core Game Logic (Game/ namespace)
All game logic is shared between GUI and MCP modes:

- **GameState.cs**: Central state manager
  - Manages 4 players (2 teams), domino chain, remaining dominoes
  - Handles game phases: Setup, Playing, GameOver, MatchOver
  - Tracks team scores and determines winners
  - Implements dealing, move validation, and turn progression

- **Rules.cs**: Pure validation functions
  - `IsValidMove()`: Validates domino placement
  - `GetValidMoves()`: Returns all legal moves for a player
  - `IsPassValid()`: Ensures player truly cannot play before passing
  - Enforces double-6 opening rule and connection logic

- **Player.cs**: Represents each player
  - Stores hand, team assignment (TeamId 0 or 1), and IsOut state
  - Type field distinguishes Human vs Bot players
  - Methods for calculating pip counts and finding valid moves

- **Domino.cs**: Immutable domino tile
  - Stores Left/Right values (0-6 each)
  - IsFlipped flag tracks orientation in chain
  - `CanConnectTo()` determines if domino can connect to a value
  - Proper Equals/GetHashCode for [3|5] == [5|3] equivalence

- **BotAI.cs**: AI opponent logic
  - `CalculateMove()`: Selects best move for bot players
  - Strategy: Prioritizes doubles, high pip counts, with random tiebreaking
  - `ShouldPlayAggressively()`: Adjusts strategy based on score/hand state

### GUI Components (TuDominoGame.cs + Rendering/ namespace)
- **TuDominoGame.cs**: MonoGame Game subclass
  - Handles mouse/keyboard input for human player
  - Manages bot turn timing (1.5s think time)
  - Orchestrates rendering of game board, hands, and UI

- **DominoRenderer.cs**: Renders individual domino tiles
- **UIRenderer.cs**: Renders scores, player info, game log, and human hand

### MCP Server (MCP/McpServer.cs)
HTTP server implementing JSON-RPC 2.0 protocol for programmatic game control:

**Endpoints:**
- `POST /mcp/initialize` - Server capability handshake
- `POST /mcp/tools/get_game_state` - Full game state snapshot
- `POST /mcp/tools/make_move` - Play a domino (requires playerId, domino, onLeft)
- `POST /mcp/tools/get_valid_moves` - List all legal moves for a player
- `POST /mcp/tools/reset_game` - Start new match
- `POST /mcp/tools/simulate_turn` - Auto-play current bot's turn

All endpoints use JSON-RPC format with camelCase naming.

## Game Rules Implementation

1. **Starting**: Player with double-6 must play it first (GameState.cs:87-98)
2. **Turns**: Clockwise rotation, players must play if able (GameState.cs:175-189)
3. **Passing**: Only allowed when no valid moves exist (Rules.cs:126-129)
   - Passed players marked IsOut=true and skip subsequent turns
4. **Blocking**: Game ends when all players pass (GameState.cs:191-232)
   - Winner determined by lowest team pip count
   - Ties carry over 2 points to next game (NextGameDoublePoints)
5. **Winning**: First player to empty hand, or lowest pips in blocked game
6. **Match**: First team to 6 points wins the match

## Development Notes

### MonoGame Content Pipeline
- Content files in Content/ directory
- Content.mgcb defines assets to build
- GameFont.spritefont is required for text rendering
- player.png and bot.png are optional (fallback textures generated at runtime)

### State Synchronization
GameState is the single source of truth used by both GUI and MCP modes. The MCP server directly manipulates the same GameState class that the GUI uses, ensuring consistency.

### Player Indexing
- Players[0] = Human (Team 0)
- Players[1] = Bot 1 (Team 1)
- Players[2] = Bot 2 (Team 0)
- Players[3] = Bot 3 (Team 1)

TeamId 0 and TeamId 1 represent the two competing teams.

### Domino Orientation
Dominoes use IsFlipped flag rather than mutating Left/Right values. When placing a domino, GameState.PlayDomino calls `domino.Flip()` if needed to ensure proper chain connection (GameState.cs:125-137).

## WSL/Linux Graphics Setup

The game requires OpenGL/OpenAL for graphics and audio. On WSL or Linux systems, install dependencies:

```bash
sudo apt update
sudo apt install libopenal1 libgl1-mesa-glx
```

Error messages related to MonoGame/Graphics indicate missing graphics drivers (Program.cs:74-86).
