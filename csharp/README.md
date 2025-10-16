# TuDomino - C# MonoGame Implementation

A complete 4-player team domino game implementation in C# using MonoGame, featuring both GUI gameplay and headless MCP server functionality.

## Features

- **Complete Domino Game**: 4 players (1 human + 3 bots) in 2 teams
- **Authentic Rules**: Implements traditional TuDomino rules with proper scoring
- **Visual Interface**: MonoGame-powered graphics with programmatically generated domino textures
- **Bot AI**: Simple but effective AI opponents with strategic thinking
- **MCP Server**: Headless HTTP server for external integrations
- **Cross-Platform**: Works on Windows, Mac, and Linux (including WSL)

## Requirements

### System Requirements
- **.NET 8.0 SDK** (or .NET 6.0 minimum)
- **MonoGame dependencies**:
  - OpenGL drivers
  - Audio libraries (OpenAL)

### Platform-Specific Setup

#### Windows
```bash
# Install .NET 8.0 SDK from https://dotnet.microsoft.com/download
# MonoGame dependencies are usually included
```

#### Linux/WSL
```bash
# Install .NET 8.0
sudo apt update
sudo apt install dotnet-sdk-8.0

# Install MonoGame dependencies
sudo apt install libopenal1 libgl1-mesa-glx
```

#### Mac
```bash
# Install .NET 8.0 SDK from https://dotnet.microsoft.com/download
# Or via Homebrew:
brew install dotnet
```

## Project Structure

```
TuDominoMono/
├── TuDominoMono.csproj        # Project file with all dependencies
├── Program.cs                 # Entry point with mode switching
├── Game/
│   ├── TuDominoGame.cs       # Main MonoGame class
│   ├── GameState.cs          # Game state management
│   ├── Rules.cs              # Rule validation and game logic
│   ├── Domino.cs             # Domino representation
│   ├── Player.cs             # Player and team management
│   └── BotAI.cs              # Bot strategy and decision making
├── Rendering/
│   ├── DominoRenderer.cs     # Programmatic domino texture generation
│   └── UIRenderer.cs         # UI drawing (scores, logs, player areas)
├── MCP/
│   └── McpServer.cs          # HTTP-based MCP server
└── Content/
    ├── Content.mgcb          # MonoGame content pipeline
    ├── GameFont.spritefont   # Font for UI text
    ├── player.png            # Human player avatar
    └── bot.png               # Bot player avatar
```

## Building and Running

### Build the Project
```bash
cd TuDominoMono
dotnet build
```

### Run GUI Game (Default Mode)
```bash
dotnet run
```

### Run MCP Server (Headless Mode)
```bash
# Default port 3000
dotnet run -- --mcp-server

# Custom port
dotnet run -- --mcp-server --port=8080
```

## Gameplay

### Game Rules
1. **Setup**: 4 players in 2 teams (partners sit opposite)
2. **Dealing**: Each player gets 7 dominoes from the 28-tile set (0-0 to 6-6)
3. **Starting**: Player with double-6 must play it first
4. **Turns**: Clockwise, match domino ends to open board ends
5. **Passing**: Players can pass, but once they pass they're OUT for the entire game
6. **Winning**: First to play all dominoes OR lowest pip count when blocked
7. **Scoring**: First team to 6 points wins the match

### GUI Controls
- **Left Click**: Select domino from hand
- **Left Click** (after selection): Play domino on left end of chain
- **Right Click** (after selection): Play domino on right end of chain
- **Right Click** (no selection): Pass turn
- **Middle Click**: Cancel domino selection
- **Escape**: Quit game
- **Space**: Continue after game/match end

### Team Layout
```
     Bot 2 (Team 1)
         Top

Bot 1    Chain    Bot 3
(Team 2)         (Team 2)
Left             Right

      Human (Team 1)
        Bottom
```

## MCP Server API

The MCP server provides HTTP endpoints for programmatic game control:

### Endpoints

#### Initialize MCP Connection
```bash
curl -X POST http://localhost:3000/mcp/initialize \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "method": "initialize", "id": 1}'
```

#### Get Game State
```bash
curl -X POST http://localhost:3000/mcp/tools/get_game_state \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "method": "get_game_state", "id": 1}'
```

#### Make a Move
```bash
curl -X POST http://localhost:3000/mcp/tools/make_move \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "make_move",
    "params": {
      "playerId": 0,
      "domino": {"left": 6, "right": 6},
      "onLeft": false
    },
    "id": 1
  }'
```

#### Get Valid Moves
```bash
curl -X POST http://localhost:3000/mcp/tools/get_valid_moves \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "method": "get_valid_moves",
    "params": {"playerId": 0},
    "id": 1
  }'
```

#### Simulate Bot Turn
```bash
curl -X POST http://localhost:3000/mcp/tools/simulate_turn \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "method": "simulate_turn", "id": 1}'
```

#### Reset Game
```bash
curl -X POST http://localhost:3000/mcp/tools/reset_game \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "method": "reset_game", "id": 1}'
```

### Response Format
All responses follow JSON-RPC 2.0 format:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    // Response data here
  }
}
```

## Bot AI Strategy

The bot AI implements a simple but effective strategy:

1. **Preference for Doubles**: Prioritizes playing double dominoes (harder to block)
2. **High Value First**: Among similar moves, prefers higher pip counts
3. **Aggressive/Conservative**: Adapts strategy based on team scores
4. **Auto-Pass**: Automatically passes when no valid moves (required by rules)
5. **Blocking Logic**: Attempts to block opponents when beneficial

## Technical Implementation

### Domino Rendering
- **Programmatic Generation**: All domino textures created at runtime
- **Standard Layouts**: Uses authentic domino pip patterns
- **Caching**: Generates textures once and reuses for performance
- **Multiple Orientations**: Supports both vertical and horizontal dominoes

### Game State Management
- **Immutable Rules**: Core game rules strictly enforced
- **State Validation**: All moves validated before execution
- **Comprehensive Logging**: Detailed game log for debugging and replay

### Performance Considerations
- **Efficient Rendering**: Minimal draw calls using SpriteBatch
- **Texture Caching**: Domino textures generated once and cached
- **Smart Updates**: Only redraws when game state changes

## Troubleshooting

### Build Issues
```bash
# If MonoGame packages fail to restore:
dotnet restore --force

# Clean and rebuild:
dotnet clean
dotnet build
```

### Runtime Issues

#### Graphics Errors (Linux/WSL)
```bash
# Install missing graphics libraries:
sudo apt install libgl1-mesa-glx libegl1-mesa

# For audio issues:
sudo apt install libopenal1
```

#### Font Loading Issues
- Ensure `GameFont.spritefont` is in the Content directory
- Check that Content.mgcb includes the font file
- Verify MonoGame Content Pipeline is working

#### MCP Server Issues
- Check port availability: `netstat -tulpn | grep :3000`
- Test with curl to verify endpoints are responding
- Check firewall settings if connecting remotely

## Development Notes

### Adding New Features
1. **Game Rules**: Modify `Rules.cs` for rule changes
2. **AI Behavior**: Update `BotAI.cs` for strategy improvements
3. **UI Elements**: Extend `UIRenderer.cs` for new interface components
4. **MCP Endpoints**: Add new methods to `McpServer.cs`

### Code Organization
- **Separation of Concerns**: Game logic, rendering, and networking are separate
- **Testable Design**: Core game logic is independent of MonoGame
- **Extensible Architecture**: Easy to add new player types or game modes

## License

This is a proof-of-concept implementation for educational and demonstration purposes.