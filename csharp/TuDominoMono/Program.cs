using TuDominoMono.Game;
using TuDominoMono.MCP;

namespace TuDominoMono;

class Program
{
    static async Task Main(string[] args)
    {
        Console.WriteLine("TuDomino - Domino Game");
        Console.WriteLine("=====================");

        // Check for MCP server mode
        if (args.Length > 0 && args[0] == "--mcp-server")
        {
            Console.WriteLine("Starting in MCP Server mode...");
            await RunMcpServer(args);
        }
        else
        {
            Console.WriteLine("Starting in GUI mode...");
            RunGuiGame();
        }
    }

    private static async Task RunMcpServer(string[] args)
    {
        int port = 3000;

        // Parse port if provided
        if (args.Length > 1 && args[1].StartsWith("--port="))
        {
            if (int.TryParse(args[1].Substring(7), out int customPort))
            {
                port = customPort;
            }
        }

        var server = new McpServer(port);

        // Handle Ctrl+C gracefully
        Console.CancelKeyPress += (sender, e) =>
        {
            e.Cancel = true;
            Console.WriteLine("\nShutting down server...");
            server.Stop();
        };

        try
        {
            await server.StartAsync();
        }
        catch (Exception ex)
        {
            Console.WriteLine($"Server error: {ex.Message}");
        }

        Console.WriteLine("Server stopped.");
    }

    private static void RunGuiGame()
    {
        try
        {
            using var game = new TuDominoGame();
            game.Run();
        }
        catch (Exception ex)
        {
            Console.WriteLine($"Game error: {ex.Message}");
            Console.WriteLine($"Stack trace: {ex.StackTrace}");

            // Try to provide helpful information
            if (ex.Message.Contains("MonoGame") || ex.Message.Contains("Graphics"))
            {
                Console.WriteLine();
                Console.WriteLine("This appears to be a graphics-related error.");
                Console.WriteLine("Make sure you have the following installed:");
                Console.WriteLine("- .NET 8.0 Runtime");
                Console.WriteLine("- OpenGL drivers");
                Console.WriteLine("- MonoGame dependencies");
                Console.WriteLine();
                Console.WriteLine("On WSL/Linux, you may need to install additional packages:");
                Console.WriteLine("sudo apt update");
                Console.WriteLine("sudo apt install libopenal1 libgl1-mesa-glx");
            }

            Environment.Exit(1);
        }
    }
}