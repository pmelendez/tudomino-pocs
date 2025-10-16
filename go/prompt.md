Create a complete working TuDomino domino game in Go using Ebitengine (Ebiten). This is a PoC for a 4-player team domino game (1 human + 3 bots).

## Project Requirements

### Setup
- Create a new Go module: `go mod init tudomino`
- Use Ebitengine v2.7 or latest
- Works on Mac and Linux (WSL)
- Project structure:
```
  tudomino/
  ├── go.mod
  ├── go.sum
  ├── main.go          # Entry point
  ├── game/
  │   ├── state.go     # Game state
  │   ├── rules.go     # Rule validation
  │   ├── domino.go    # Domino type
  │   ├── player.go    # Player/Bot
  │   └── bot.go       # Bot AI
  ├── ui/
  │   ├── game.go      # Main Ebiten game
  │   ├── render.go    # Rendering functions
  │   └── input.go     # Input handling
  ├── mcp/
  │   └── server.go    # MCP HTTP server
  └── assets/
      ├── player.png
      └── bot.png
```

### Core Rules Implementation (from rules.md)
Implement these exact rules:
1. **Setup**: 4 players, 2 teams (partners opposite), each draws 7 dominoes from 28 tiles (0-0 to 6-6)
2. **Starting**: Player with double-6 must play it first
3. **Turns**: Clockwise, match domino ends to open board ends
4. **Passing**: If player says "pass" they're OUT for the game (critical!)
5. **Win Conditions**: 
   - Regular: First to play all 7 dominoes
   - Blocked: Lowest pip count wins (tie between opposing teams = next game worth 2 pts)
6. **Scoring**: First to 6 points wins
7. **Invalid Plays**: Auto-loss on illegal move, unnecessary pass, or retraction

### Visual Requirements
- **Dominoes**: Generate domino images using Ebitengine's vector graphics:
  - Use `ebitenutil` or `vector` package to draw shapes
  - Draw rounded rectangles (white/cream fill)
  - Draw pips as filled circles in standard positions
  - Generate 28 unique domino images at startup
  - Size: 60x120 pixels
  - Cache as *ebiten.Image
- **Board**:
  - Central play area
  - Show domino chain with proper layout
  - Handle wrapping when chain is long
  - Highlight valid positions on hover
- **Players**:
  - 4 positions: Bottom (human), Left/Top/Right (bots)
  - Load player.png and bot.png using `ebitenutil.NewImageFromFile`
  - Display domino counts
  - Highlight active player with border/color
- **Human Hand**: Bottom of screen, clickable dominoes
- **Score Display**: Team scores prominently shown
- **Game Log**: Recent moves/events (last 5-10 actions)
- **Text**: Use `ebitenutil.DebugPrint` or embed a font

### Bot AI
Simple working AI:
- Find all valid moves for current bot
- Play highest value domino, prefer doubles
- Pass if no moves (OUT for game!)
- Use time.Sleep for ~1 second delay between moves

### MCP Server Implementation
HTTP-based MCP server (Go's strength):
- When launched with `-mcp` flag, start HTTP server on `:3000`
- Run game logic headless (no window)
- Use `net/http` and `encoding/json`
- **Endpoints** (JSON-RPC 2.0):
  1. `POST /` - Main JSON-RPC endpoint handling:
     - `initialize` method
     - `tools/get_game_state`
     - `tools/make_move`
     - `tools/get_valid_moves`
     - `tools/reset_game`
     - `tools/simulate_turn`
- Return proper JSON-RPC structure: {jsonrpc: "2.0", id, result}

In GUI mode, run Ebiten game window.

### Game Flow
1. Shuffle and deal 7 dominoes to each player
2. Determine starter (has 6-6)
3. Game loop:
   - Update game state
   - Handle input (mouse clicks on dominoes/board)
   - Bot turns: auto-play after delay
   - Validate moves per rules
   - Check win conditions
   - Update score, start next game
4. Continue until team reaches 6 points

### Technical Details
- Main type implements `ebiten.Game` interface (Update, Draw, Layout)
- Use `ebiten.RunGame()` to start
- Window size: 1280x720
- Target 60 FPS
- Use `ebiten.CursorPosition()` for mouse input
- Use `ebiten.IsMouseButtonPressed()` for clicks
- Dependencies in go.mod:
```
  github.com/hajimehoshi/ebiten/v2
```

### Code Structure
```go
// Example structure
type Game struct {
    state *game.State
    // ... rendering state
}

func (g *Game) Update() error {
    // Handle input
    // Bot AI
    // Game logic
}

func (g *Game) Draw(screen *ebiten.Image) {
    // Render everything
}

func main() {
    if len(os.Args) > 1 && os.Args[1] == "-mcp" {
        // Start MCP server
        mcp.StartServer()
    } else {
        // Run GUI
        ebiten.SetWindowSize(1280, 720)
        ebiten.SetWindowTitle("TuDomino")
        g := &ui.Game{}
        g.Init()
        ebiten.RunGame(g)
    }
}
```

### Deliverables
1. Complete working code, all files
2. README.md with:
   - Install: `go get github.com/hajimehoshi/ebiten/v2`
   - Build: `go build`
   - Run game: `./tudomino`
   - Run MCP: `./tudomino -mcp`
   - Example curl commands for MCP
3. Well-commented code, especially rule logic

Create a fully functional game that compiles and runs immediately with `go run .`
