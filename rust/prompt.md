Create a complete working TuDomino domino game in Rust using the Bevy engine. This is a PoC for a 4-player team domino game (1 human + 3 bots).

## Project Requirements

### Setup
- Create a new Bevy project targeting desktop (Mac/WSL compatible)
- Use Bevy 0.14 or latest stable
- Project structure:
```
  tudomino-bevy/
  ├── Cargo.toml
  ├── src/
  │   ├── main.rs           # Entry point with MCP mode switch
  │   ├── game/
  │   │   ├── mod.rs
  │   │   ├── state.rs      # Game state and rules
  │   │   ├── rules.rs      # Rule validation
  │   │   ├── domino.rs     # Domino structure
  │   │   └── bot.rs        # Bot AI
  │   ├── ui/
  │   │   ├── mod.rs
  │   │   └── rendering.rs  # Visual rendering
  │   └── mcp/
  │       ├── mod.rs
  │       └── server.rs     # MCP server
  └── assets/
      ├── player.png        # Placeholder (we'll provide)
      └── bot.png           # Placeholder (we'll provide)
```

### Core Rules Implementation (from rules.md)
Implement these exact rules:
1. **Setup**: 4 players, 2 teams (partners opposite), each draws 7 dominoes from 28 tiles (0-0 to 6-6)
2. **Starting**: Player with double-6 must play it first
3. **Turns**: Clockwise, match domino ends to open board ends
4. **Passing**: If player says "pass" they're OUT for the game (critical rule!)
5. **Win Conditions**: 
   - Regular: First to play all 7 dominoes
   - Blocked: Lowest pip count wins (if tie between opposing teams, next game is worth 2 points)
6. **Scoring**: First to 6 points wins the match
7. **Invalid Plays**: Auto-loss if illegal move, unnecessary pass, or playing then retracting

### Visual Requirements
- **Dominoes**: Generate domino images programmatically using Bevy's shapes/rendering
  - Draw rectangles with rounded corners
  - Draw pips as circles (use standard domino pip positions)
  - Colors: White/cream background, black pips
  - Size: ~60x120 pixels
- **Board**: 
  - Center area for domino chain
  - Show both ends clearly
  - Handle wrapping/layout when chain grows
- **Players**:
  - Show 4 positions (bottom=human, left/top/right=bots)
  - Display avatar (player.png for human, bot.png for bots)
  - Show domino count for each player
  - Highlight current player's turn
- **Human Hand**: Show all 7 dominoes at bottom, clickable
- **Score Display**: Show team scores (You & Partner vs Bot Team)
- **Game Log**: Text area showing moves/passes/wins

### Bot AI
Simple but functional AI for 3 bots:
- Find all valid moves
- Priority: Play doubles first, then highest value dominoes
- Pass if no valid moves (remember: passing = out of game!)
- Bots play automatically with ~1 second delay

### MCP Server Implementation
Implement an MCP server that runs when launched with `--mcp-server` flag:
- Use stdio transport (read from stdin, write to stdout)
- Implement JSON-RPC 2.0 protocol
- **Tools to expose**:
  1. `initialize`: MCP initialization handshake
  2. `get_game_state`: Returns JSON with:
     - Current board chain
     - Each player's hand (hide human's for testing fairness)
     - Current turn
     - Scores
     - Valid moves for current player
  3. `make_move`: Execute a move (player_id, domino, position)
  4. `get_valid_moves`: Return list of legal moves for current player
  5. `reset_game`: Start a new game
  6. `simulate_turn`: Let current bot play automatically

When NOT in MCP mode, run the full GUI game.

### Game Flow
1. Initialize game: shuffle, deal 7 to each player
2. Find player with 6-6, they start
3. Render board and hands
4. If human turn: wait for click on domino, then click on board position
5. If bot turn: AI calculates move, plays automatically after delay
6. Check win condition after each play
7. Display winner, update score
8. Start next game (continue to 6 points)

### Technical Details
- Use Bevy's ECS for game entities
- Handle window resizing gracefully
- Add basic error handling
- Use `crossbeam` or `tokio` for MCP server threading if needed
- Cargo.toml should include: bevy, serde, serde_json for MCP

### Deliverables
1. Complete working code with all files
2. README.md with:
   - Build instructions: `cargo build --release`
   - Run game: `cargo run --release`
   - Run MCP server: `cargo run --release -- --mcp-server`
   - Example MCP commands
3. Comments explaining key rule implementations

Build this as a complete, working game that can be compiled and played immediately.
