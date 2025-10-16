# TuDomino - Go Implementation

A complete 4-player domino game implementation in Go using Ebitengine for graphics and an HTTP-based MCP (Model Context Protocol) server for external control.

## Features

- **Complete Domino Game Logic**: Implements traditional 4-player team domino rules
- **4 Players**: 1 human player + 3 AI bots
- **Team Play**: Players 0,2 vs Players 1,3
- **Bot AI**: Simple but effective AI with strategic decision making
- **Ebitengine Graphics**: Beautiful 2D graphics with generated domino images
- **MCP Server**: HTTP-based server for external game control
- **Full Rule Validation**: Enforces all traditional domino rules

## Project Structure

```
tudomino/
├── go.mod              # Go module definition
├── go.sum              # Go module checksums
├── main.go             # GUI entry point (requires X11)
├── main_headless.go    # Headless entry point
├── demo.go             # Game logic demonstration
├── game/               # Core game logic
│   ├── domino.go       # Domino types and sets
│   ├── player.go       # Player management
│   ├── bot.go          # Bot AI logic
│   ├── rules.go        # Game rules validation
│   ├── state.go        # Game state management
│   └── game_test.go    # Core game tests
├── ui/                 # Ebitengine UI components
│   ├── game.go         # Main game implementation
│   ├── render.go       # Rendering system
│   └── input.go        # Input handling
├── mcp/                # MCP HTTP server
│   ├── server.go       # HTTP server implementation
│   ├── standalone.go   # Headless game wrapper
│   └── mcp_test.go     # MCP tests
└── assets/             # Game assets
    ├── player.png      # Human player image
    └── bot.png         # Bot player image
```

## Installation

### Prerequisites

For GUI mode, you need X11 development libraries:

```bash
# Ubuntu/Debian
sudo apt-get install libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libgl1-mesa-dev libglu1-mesa-dev libasound2-dev

# macOS (with Homebrew)
# No additional dependencies needed

# Windows
# No additional dependencies needed
```

### Install Dependencies

```bash
go get github.com/hajimehoshi/ebiten/v2
```

### Build

```bash
# Build GUI version (requires X11 libraries)
go build -o tudomino main.go

# Build headless version (no graphics dependencies)
go build -o tudomino_headless main_headless.go
```

## Usage

### Run GUI Game

```bash
# Run the graphical version
./tudomino

# Or directly with go run
go run main.go
```

**Controls:**
- Click dominoes in your hand to select them
- If domino can only be played on one side, it plays immediately
- If domino can be played on both sides, click left/right side of board
- Press SPACE to pass when you have no valid moves
- Game continues until a team reaches 6 points

### Run MCP Server

```bash
# Start the MCP HTTP server on port 3000
./tudomino_headless -mcp

# Or directly with go run
go run main_headless.go -mcp
```

### Run Demo

```bash
# See a demonstration of the game logic
go run demo.go
```

## MCP Server API

The MCP server provides a JSON-RPC 2.0 HTTP API on port 3000.

### Initialize

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"initialize","id":1}'
```

### Get Game State

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"tools/get_game_state","id":2}'
```

Response includes:
- Current game number and scores
- All player information
- Board state (left/right ends, domino count)
- Human player's hand (if it's their turn)
- Game log of recent events

### Make Move (Human Player)

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{
    "jsonrpc":"2.0",
    "method":"tools/make_move",
    "params":{
      "domino_left":3,
      "domino_right":5,
      "side":"left"
    },
    "id":3
  }'
```

### Get Valid Moves

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"tools/get_valid_moves","id":4}'
```

### Simulate Bot Turn

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"tools/simulate_turn","id":5}'
```

### Reset Game

```bash
curl -X POST http://localhost:3000 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"tools/reset_game","id":6}'
```

## Game Rules

### Setup
- 4 players in 2 teams: Team 0 (players 0,2) vs Team 1 (players 1,3)
- Each player draws 7 dominoes from the full set (28 dominoes: 0-0 to 6-6)
- Player with double-6 must start

### Gameplay
- Turns proceed clockwise: 0 → 1 → 2 → 3 → 0...
- Players must match domino ends to open board ends
- If no valid moves, player can pass but becomes OUT for the entire game
- **Critical**: Passing is permanent - player cannot play again this game

### Winning
- **Regular Win**: First player to play all 7 dominoes
- **Blocked Game**: When no player can move, team with lowest total pip count wins
- **Tie**: If teams have equal pip counts, next game is worth 2 points

### Scoring
- First team to 6 points wins the match
- Each game win = 1 point (+ any tie carryover)

### Invalid Plays (Auto-Loss)
- Playing wrong domino
- Unnecessary pass (when valid moves exist)
- Playing out of turn

## Testing

Run all tests:

```bash
# Test core game logic
go test ./game

# Test MCP server
go test ./mcp

# Test everything
go test ./...
```

## Development

### Bot AI Strategy

The bot AI uses a simple but effective strategy:

1. **Prefer doubles** - They block opponents more effectively
2. **Play high-value dominoes** - Reduce hand value for blocked games
3. **Consider board position** - Try to create favorable end pips
4. **Simple teammate awareness** - Slight preference for common pip values

### Adding Features

- **Advanced AI**: Implement card counting, team coordination
- **Network Play**: Add multiplayer support
- **Tournament Mode**: Best-of-N matches
- **Statistics**: Track win rates, favorite plays
- **Themes**: Different visual styles

## Troubleshooting

### GUI Won't Start
- Install X11 development libraries (see Prerequisites)
- Use headless mode: `go run main_headless.go -mcp`

### Build Errors
- Ensure Go 1.21+ is installed
- Run `go mod tidy` to clean dependencies
- Check that all dependencies are available

### MCP Server Issues
- Ensure port 3000 is available
- Check firewall settings
- Verify JSON-RPC request format

## Architecture Notes

### Game Logic
- **Stateless validation**: Rules don't modify state, only validate
- **Immutable dominoes**: Domino values never change after creation
- **Clear separation**: Game logic independent of UI/MCP

### UI System
- **Vector graphics**: Dominoes generated programmatically
- **Component-based**: Separate rendering, input, and game logic
- **Responsive**: Handles window resizing and different screen sizes

### MCP Integration
- **Headless operation**: Game runs without graphics in MCP mode
- **JSON-RPC 2.0**: Standard protocol for external tool integration
- **RESTful design**: Clear, predictable API endpoints

## License

This is a proof-of-concept implementation created for demonstration purposes.

## Contributing

This is a PoC project, but contributions for learning purposes are welcome:

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

---

**Enjoy playing TuDomino!** 🎯🎮