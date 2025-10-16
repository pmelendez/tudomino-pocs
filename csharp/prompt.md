Create a complete working TuDomino domino game in C# using MonoGame. This is a PoC for a 4-player team domino game (1 human + 3 bots).

## Project Requirements

### Setup
- Create a MonoGame DesktopGL project (cross-platform: Mac/WSL compatible)
- Target .NET 8.0 or .NET 6.0
- Project structure:
```
  TuDominoMono/
  ├── TuDominoMono.csproj
  ├── Program.cs          # Entry point with MCP mode switch
  ├── Game/
  │   ├── TuDominoGame.cs    # Main game class
  │   ├── GameState.cs       # Game state management
  │   ├── Rules.cs           # Rule validation
  │   ├── Domino.cs          # Domino class
  │   ├── Player.cs          # Player/Bot classes
  │   └── BotAI.cs           # Bot logic
  ├── Rendering/
  │   ├── DominoRenderer.cs  # Draw dominoes
  │   └── UIRenderer.cs      # Draw UI
  ├── MCP/
  │   └── McpServer.cs       # MCP server
  └── Content/
      ├── player.png
      └── bot.png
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
- **Dominoes**: Generate domino textures programmatically:
  - Use MonoGame's SpriteBatch and primitives (or RenderTarget2D)
  - Draw rectangles with rounded corners
  - Draw pips as circles using standard domino pip layouts
  - Colors: White/cream background (#F5F5DC), black pips
  - Size: 60x120 pixels
  - Cache generated textures for performance
- **Board**:
  - Center area showing domino chain
  - Handle layout and wrapping
  - Highlight valid play positions on hover
- **Players**:
  - 4 positions: Bottom (human), Left/Top/Right (bots)
  - Load and display player.png / bot.png avatars
  - Show domino count for each player
  - Highlight whose turn it is
- **Human Hand**: Display 7 dominoes at bottom, mouse clickable
- **Score Panel**: Team scores clearly displayed
- **Game Log**: Scrolling text log of moves/events
- **UI**: Use SpriteFont for text rendering

### Bot AI
Simple functional AI:
- Calculate all valid moves for bot's hand
- Strategy: Prefer doubles, then highest pip count
- Auto-pass if no moves (remember: passing = out!)
- Add ~1 second delay between bot moves for visual clarity

### MCP Server Implementation
Create an HTTP-based MCP server (easier in C# than stdio):
- When launched with `--mcp-server` argument, run headless with HTTP server on port 3000
- Use ASP.NET Core Minimal APIs or HttpListener
- Implement JSON-RPC 2.0 endpoints
- **Tools/Endpoints**:
  1. `POST /mcp/initialize`: MCP handshake
  2. `POST /mcp/tools/get_game_state`: Returns game state JSON
  3. `POST /mcp/tools/make_move`: Execute move {playerId, domino, position}
  4. `POST /mcp/tools/get_valid_moves`: List legal moves
  5. `POST /mcp/tools/reset_game`: New game
  6. `POST /mcp/tools/simulate_turn`: Auto-play current bot

Return proper JSON-RPC responses with id, result/error fields.

In GUI mode, run normal MonoGame window.

### Game Flow
1. Deal 7 dominoes to each player
2. Find 6-6 holder, they start
3. Main game loop:
   - Draw everything
   - If human turn: handle mouse input (click domino, click board position)
   - If bot turn: calculate and play move after delay
   - Validate move, update state
   - Check win conditions
   - Update score, start new game if needed
4. Play until one team reaches 6 points

### Technical Details
- Inherit from Microsoft.Xna.Framework.Game
- Use GameTime for timing/delays
- Implement proper MonoGame Update/Draw pattern
- Add System.Text.Json for MCP serialization
- Handle both keyboard (ESC to quit) and mouse input
- Window size: 1280x720

### Deliverables
1. Complete working solution with all files
2. README.md with:
   - Build: `dotnet build`
   - Run game: `dotnet run`
   - Run MCP: `dotnet run -- --mcp-server`
   - MCP usage examples (curl commands)
3. Comments on rule implementations
4. .csproj file with all dependencies (MonoGame.Framework.DesktopGL, ASP.NET Core if using)

Build a complete, immediately playable game.
