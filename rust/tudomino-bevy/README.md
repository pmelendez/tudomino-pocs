# TuDomino - Rust/Bevy Implementation

A complete implementation of the TuDomino domino game built with Rust and the Bevy engine. This is a 4-player team domino game featuring 1 human player and 3 AI bots.

## Features

- **Complete TuDomino Rules**: Implements all official TuDomino rules including the critical "pass = out" rule
- **Visual Game Interface**: Built with Bevy engine featuring:
  - Programmatically generated domino graphics with proper pip positioning
  - Interactive human hand (clickable dominoes)
  - Real-time game board display
  - Score tracking and game log
  - Player status indicators
- **AI Opponents**: 3 intelligent bots with strategic play prioritizing doubles and high-value dominoes
- **MCP Server Mode**: Full Model Context Protocol server implementation for external tool integration

## Game Rules

TuDomino follows these specific rules:

1. **Setup**: 4 players in 2 teams (partners sit opposite), each draws 7 dominoes from a 28-tile set (0-0 to 6-6)
2. **Starting**: Player with double-6 must play it first
3. **Turns**: Clockwise play, match domino ends to open board ends
4. **Critical Rule**: If a player says "pass" they are OUT for the entire game (not just the turn)
5. **Win Conditions**:
   - Regular: First to play all 7 dominoes
   - Blocked: Lowest pip count wins (ties between opposing teams make next game worth 2 points)
6. **Scoring**: First team to 6 points wins the match
7. **Invalid Plays**: Result in auto-loss

## Build Instructions

### Prerequisites

- Rust 1.70+ (install from [rustup.rs](https://rustup.rs/))
- Linux: Required system packages for Bevy
  ```bash
  # Ubuntu/Debian
  sudo apt install pkg-config libx11-dev libasound2-dev libudev-dev libxkbcommon-x11-0

  # Fedora
  sudo dnf install pkgconf-devel libX11-devel alsa-lib-devel systemd-devel libxkbcommon-x11-devel
  ```

### Building

```bash
# Clone/navigate to the project directory
cd tudomino-bevy

# Build the project
cargo build --release
```

## Running the Game

### GUI Mode (Default)

Run the visual game interface:

```bash
cargo run --release
```

**Controls:**
- Click on a domino in your hand to select it
- Click on the left or right end of the domino chain to play the selected domino
- Use "New Game" button to start a new game after one ends
- Use "Reset Match" button to reset the entire match score

### MCP Server Mode

Run as an MCP server for external tool integration:

```bash
cargo run --release -- --mcp-server
```

The server uses stdin/stdout for JSON-RPC 2.0 communication.

## MCP Server API

When running in MCP server mode, the following tools are available:

### `get_game_state`
Returns the current game state including players, board chain, scores, and valid moves.

**Parameters:** None

**Example Response:**
```json
{
  "players": [...],
  "chain": [...],
  "current_player": 0,
  "phase": "Playing",
  "score": {"team_a": 2, "team_b": 1},
  "chain_ends": {"left": 6, "right": 3}
}
```

### `make_move`
Execute a move for a player.

**Parameters:**
- `player_id` (integer): Player ID (0-3)
- `domino_left` (integer): Left value of domino (0-6)
- `domino_right` (integer): Right value of domino (0-6)
- `position` (string): "left" or "right" end of chain
- `flipped` (boolean): Whether to flip the domino

**Example:**
```json
{
  "player_id": 0,
  "domino_left": 3,
  "domino_right": 6,
  "position": "right",
  "flipped": false
}
```

### `get_valid_moves`
Get all legal moves for a player.

**Parameters:**
- `player_id` (integer): Player ID (0-3)

### `reset_game`
Start a new game.

**Parameters:** None

### `simulate_turn`
Let the current bot player make an automatic move.

**Parameters:** None

### `pass_turn`
Pass the current player's turn (only allowed when no valid moves exist).

**Parameters:**
- `player_id` (integer): Player ID (0-3)

## Example MCP Commands

```bash
# Get current game state
echo '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"get_game_state","arguments":{}},"id":1}' | cargo run --release -- --mcp-server

# Make a move
echo '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"make_move","arguments":{"player_id":0,"domino_left":6,"domino_right":6,"position":"left","flipped":false}},"id":2}' | cargo run --release -- --mcp-server

# Let bot play automatically
echo '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"simulate_turn","arguments":{}},"id":3}' | cargo run --release -- --mcp-server
```

## Project Structure

```
tudomino-bevy/
├── Cargo.toml           # Dependencies and build config
├── src/
│   ├── main.rs          # Entry point with MCP mode switch
│   ├── game/
│   │   ├── mod.rs       # Game module exports
│   │   ├── state.rs     # Game state and logic
│   │   ├── rules.rs     # Rule validation
│   │   ├── domino.rs    # Domino data structures
│   │   └── bot.rs       # Bot AI implementation
│   ├── ui/
│   │   ├── mod.rs       # UI module exports
│   │   └── rendering.rs # Visual rendering system
│   └── mcp/
│       ├── mod.rs       # MCP module exports
│       └── server.rs    # MCP server implementation
└── README.md
```

## Technical Details

- **Engine**: Bevy 0.14 (latest stable at time of development)
- **Graphics**: Programmatically generated domino sprites using Bevy's 2D rendering
- **AI**: Simple but effective bot strategy prioritizing doubles and high-value plays
- **Networking**: JSON-RPC 2.0 over stdin/stdout for MCP server mode
- **Platform Support**: Desktop (Linux/WSL tested, should work on macOS/Windows)

## Development Notes

The implementation follows TuDomino rules exactly as specified, with particular attention to:

- The critical "pass = out of game" rule (not just skipping a turn)
- Proper domino chain connection validation
- Team scoring with blocked game pip counting
- Double-6 starting requirement
- Strategic bot AI that provides challenging gameplay

The codebase includes comprehensive tests and follows Rust best practices with proper error handling and type safety.