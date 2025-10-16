using System.Net;
using System.Text;
using System.Text.Json;
using TuDominoMono.Game;

namespace TuDominoMono.MCP;

public class McpServer
{
    private readonly HttpListener httpListener;
    private readonly GameState gameState;
    private readonly int port;
    private bool isRunning;

    public McpServer(int port = 3000)
    {
        this.port = port;
        httpListener = new HttpListener();
        httpListener.Prefixes.Add($"http://localhost:{port}/");
        gameState = new GameState();
        gameState.StartNewMatch();
    }

    public async Task StartAsync()
    {
        httpListener.Start();
        isRunning = true;
        Console.WriteLine($"MCP Server started on http://localhost:{port}");
        Console.WriteLine("Available endpoints:");
        Console.WriteLine("  POST /mcp/initialize");
        Console.WriteLine("  POST /mcp/tools/get_game_state");
        Console.WriteLine("  POST /mcp/tools/make_move");
        Console.WriteLine("  POST /mcp/tools/get_valid_moves");
        Console.WriteLine("  POST /mcp/tools/reset_game");
        Console.WriteLine("  POST /mcp/tools/simulate_turn");
        Console.WriteLine();

        while (isRunning)
        {
            try
            {
                var context = await httpListener.GetContextAsync();
                _ = Task.Run(() => HandleRequest(context));
            }
            catch (Exception ex) when (ex is HttpListenerException || ex is ObjectDisposedException)
            {
                // Expected when stopping the server
                break;
            }
        }
    }

    public void Stop()
    {
        isRunning = false;
        httpListener?.Stop();
        httpListener?.Close();
    }

    private async Task HandleRequest(HttpListenerContext context)
    {
        try
        {
            var request = context.Request;
            var response = context.Response;

            // Set CORS headers
            response.Headers.Add("Access-Control-Allow-Origin", "*");
            response.Headers.Add("Access-Control-Allow-Methods", "POST, OPTIONS");
            response.Headers.Add("Access-Control-Allow-Headers", "Content-Type");

            if (request.HttpMethod == "OPTIONS")
            {
                response.StatusCode = 200;
                response.Close();
                return;
            }

            if (request.HttpMethod != "POST")
            {
                await SendError(response, -32601, "Method not found", null);
                return;
            }

            // Read request body
            string requestBody;
            using (var reader = new StreamReader(request.InputStream))
            {
                requestBody = await reader.ReadToEndAsync();
            }

            JsonRpcRequest? jsonRpcRequest = null;
            try
            {
                jsonRpcRequest = JsonSerializer.Deserialize<JsonRpcRequest>(requestBody);
            }
            catch
            {
                await SendError(response, -32700, "Parse error", null);
                return;
            }

            if (jsonRpcRequest == null)
            {
                await SendError(response, -32600, "Invalid Request", null);
                return;
            }

            // Route to appropriate handler
            var path = request.Url?.AbsolutePath ?? "";
            var result = path switch
            {
                "/mcp/initialize" => HandleInitialize(jsonRpcRequest),
                "/mcp/tools/get_game_state" => HandleGetGameState(jsonRpcRequest),
                "/mcp/tools/make_move" => HandleMakeMove(jsonRpcRequest),
                "/mcp/tools/get_valid_moves" => HandleGetValidMoves(jsonRpcRequest),
                "/mcp/tools/reset_game" => HandleResetGame(jsonRpcRequest),
                "/mcp/tools/simulate_turn" => HandleSimulateTurn(jsonRpcRequest),
                _ => throw new Exception("Unknown endpoint")
            };

            await SendResponse(response, jsonRpcRequest.Id, result);
        }
        catch (Exception ex)
        {
            await SendError(context.Response, -32603, "Internal error", ex.Message);
        }
    }

    private object HandleInitialize(JsonRpcRequest request)
    {
        return new
        {
            protocolVersion = "2024-11-05",
            capabilities = new
            {
                tools = new { }
            },
            serverInfo = new
            {
                name = "tudomino-server",
                version = "1.0.0"
            }
        };
    }

    private object HandleGetGameState(JsonRpcRequest request)
    {
        return new
        {
            phase = gameState.Phase.ToString(),
            currentPlayerIndex = gameState.CurrentPlayerIndex,
            currentPlayer = new
            {
                id = gameState.CurrentPlayer.Id,
                name = gameState.CurrentPlayer.Name,
                type = gameState.CurrentPlayer.Type.ToString(),
                teamId = gameState.CurrentPlayer.TeamId,
                handCount = gameState.CurrentPlayer.Hand.Count,
                isOut = gameState.CurrentPlayer.IsOut
            },
            players = gameState.Players.Select(p => new
            {
                id = p.Id,
                name = p.Name,
                type = p.Type.ToString(),
                teamId = p.TeamId,
                handCount = p.Hand.Count,
                isOut = p.IsOut,
                hand = p.Type == PlayerType.Human ? p.Hand.Select(d => new { left = d.Left, right = d.Right }).ToArray() : null
            }).ToArray(),
            dominoChain = gameState.DominoChain.Select(d => new
            {
                left = d.GetLeftValue(),
                right = d.GetRightValue(),
                isFlipped = d.IsFlipped
            }).ToArray(),
            teamScores = gameState.TeamScores,
            gameLog = gameState.GameLog.TakeLast(10).ToArray(),
            isBlocked = gameState.IsBlocked,
            winner = gameState.Winner != null ? new
            {
                id = gameState.Winner.Id,
                name = gameState.Winner.Name,
                teamId = gameState.Winner.TeamId
            } : null,
            chainEnds = gameState.DominoChain.Count > 0 ? new
            {
                left = gameState.LeftEnd,
                right = gameState.RightEnd
            } : null
        };
    }

    private object HandleMakeMove(JsonRpcRequest request)
    {
        var parameters = request.Params as JsonElement?;
        if (parameters == null)
        {
            throw new ArgumentException("Parameters required");
        }

        var playerId = parameters.Value.GetProperty("playerId").GetInt32();
        var dominoLeft = parameters.Value.GetProperty("domino").GetProperty("left").GetInt32();
        var dominoRight = parameters.Value.GetProperty("domino").GetProperty("right").GetInt32();
        var onLeft = parameters.Value.GetProperty("onLeft").GetBoolean();

        var player = gameState.Players.FirstOrDefault(p => p.Id == playerId);
        if (player == null)
        {
            throw new ArgumentException($"Player {playerId} not found");
        }

        var domino = player.Hand.FirstOrDefault(d =>
            (d.Left == dominoLeft && d.Right == dominoRight) ||
            (d.Left == dominoRight && d.Right == dominoLeft));

        if (domino == null)
        {
            throw new ArgumentException("Domino not found in player's hand");
        }

        if (!Rules.IsValidMove(gameState, player, domino, onLeft))
        {
            throw new ArgumentException("Invalid move");
        }

        var success = gameState.PlayDomino(player, domino, onLeft);

        return new
        {
            success = success,
            gameState = HandleGetGameState(request)
        };
    }

    private object HandleGetValidMoves(JsonRpcRequest request)
    {
        var parameters = request.Params as JsonElement?;
        var playerId = gameState.CurrentPlayerIndex;

        if (parameters != null && parameters.Value.TryGetProperty("playerId", out var playerIdElement))
        {
            playerId = playerIdElement.GetInt32();
        }

        var player = gameState.Players.FirstOrDefault(p => p.Id == playerId);
        if (player == null)
        {
            throw new ArgumentException($"Player {playerId} not found");
        }

        var validMoves = Rules.GetValidMoves(gameState, player);

        return new
        {
            playerId = playerId,
            validMoves = validMoves.Select(move => new
            {
                domino = new { left = move.domino.Left, right = move.domino.Right },
                onLeft = move.onLeft
            }).ToArray(),
            canPass = Rules.IsPassValid(gameState, player)
        };
    }

    private object HandleResetGame(JsonRpcRequest request)
    {
        gameState.StartNewMatch();
        return new
        {
            success = true,
            message = "New match started",
            gameState = HandleGetGameState(request)
        };
    }

    private object HandleSimulateTurn(JsonRpcRequest request)
    {
        var currentPlayer = gameState.CurrentPlayer;

        if (currentPlayer.Type == PlayerType.Human)
        {
            throw new ArgumentException("Cannot simulate human turn");
        }

        var (domino, onLeft, shouldPass) = BotAI.CalculateMove(gameState, currentPlayer);

        if (shouldPass)
        {
            gameState.PassTurn();
            return new
            {
                action = "pass",
                player = currentPlayer.Name,
                success = true,
                gameState = HandleGetGameState(request)
            };
        }
        else if (domino != null)
        {
            var success = gameState.PlayDomino(currentPlayer, domino, onLeft);
            return new
            {
                action = "play",
                player = currentPlayer.Name,
                domino = new { left = domino.Left, right = domino.Right },
                onLeft = onLeft,
                success = success,
                gameState = HandleGetGameState(request)
            };
        }
        else
        {
            throw new Exception("Bot AI failed to determine move");
        }
    }

    private async Task SendResponse(HttpListenerResponse response, object? id, object result)
    {
        var jsonResponse = new
        {
            jsonrpc = "2.0",
            id = id,
            result = result
        };

        var json = JsonSerializer.Serialize(jsonResponse, new JsonSerializerOptions
        {
            PropertyNamingPolicy = JsonNamingPolicy.CamelCase
        });

        response.ContentType = "application/json";
        response.StatusCode = 200;

        var buffer = Encoding.UTF8.GetBytes(json);
        await response.OutputStream.WriteAsync(buffer, 0, buffer.Length);
        response.Close();
    }

    private async Task SendError(HttpListenerResponse response, int code, string message, object? data)
    {
        var jsonResponse = new
        {
            jsonrpc = "2.0",
            error = new
            {
                code = code,
                message = message,
                data = data
            }
        };

        var json = JsonSerializer.Serialize(jsonResponse, new JsonSerializerOptions
        {
            PropertyNamingPolicy = JsonNamingPolicy.CamelCase
        });

        response.ContentType = "application/json";
        response.StatusCode = 200; // JSON-RPC errors still return 200

        var buffer = Encoding.UTF8.GetBytes(json);
        await response.OutputStream.WriteAsync(buffer, 0, buffer.Length);
        response.Close();
    }

    private class JsonRpcRequest
    {
        public string? Jsonrpc { get; set; }
        public string? Method { get; set; }
        public object? Params { get; set; }
        public object? Id { get; set; }
    }
}