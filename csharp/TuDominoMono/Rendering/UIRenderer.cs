using Microsoft.Xna.Framework;
using Microsoft.Xna.Framework.Graphics;
using TuDominoMono.Game;

namespace TuDominoMono.Rendering;

public class UIRenderer
{
    private readonly GraphicsDevice graphicsDevice;
    private readonly SpriteFont font;
    private readonly Texture2D pixelTexture;
    private readonly Texture2D playerTexture;
    private readonly Texture2D botTexture;

    // UI Layout constants
    private const int ScorePanelWidth = 200;
    private const int GameLogHeight = 200;
    private const int PlayerAreaHeight = 150;

    public UIRenderer(GraphicsDevice graphicsDevice, SpriteFont font, Texture2D playerTexture, Texture2D botTexture)
    {
        this.graphicsDevice = graphicsDevice;
        this.font = font;
        this.playerTexture = playerTexture;
        this.botTexture = botTexture;

        // Create a 1x1 white pixel texture for drawing rectangles
        pixelTexture = new Texture2D(graphicsDevice, 1, 1);
        pixelTexture.SetData(new[] { Color.White });
    }

    public void DrawUI(SpriteBatch spriteBatch, GameState gameState, int screenWidth, int screenHeight)
    {
        DrawScorePanel(spriteBatch, gameState, screenWidth - ScorePanelWidth, 0);
        DrawGameLog(spriteBatch, gameState, 0, screenHeight - GameLogHeight, screenWidth - ScorePanelWidth);
        DrawPlayerAreas(spriteBatch, gameState, screenWidth, screenHeight);
        DrawGameStatus(spriteBatch, gameState, screenWidth / 2, 10);
    }

    private void DrawScorePanel(SpriteBatch spriteBatch, GameState gameState, int x, int y)
    {
        // Background
        var panelRect = new Rectangle(x, y, ScorePanelWidth, 300);
        spriteBatch.Draw(pixelTexture, panelRect, Color.Black * 0.7f);

        // Border
        DrawRectangleBorder(spriteBatch, panelRect, Color.White, 2);

        int textY = y + 10;
        int lineHeight = 25;

        // Title
        DrawText(spriteBatch, "SCORE", x + 10, textY, Color.Yellow);
        textY += lineHeight * 2;

        // Team scores
        DrawText(spriteBatch, $"Team 1: {gameState.TeamScores[0]}", x + 10, textY, Color.White);
        textY += lineHeight;
        DrawText(spriteBatch, $"Team 2: {gameState.TeamScores[1]}", x + 10, textY, Color.White);
        textY += lineHeight * 2;

        // Match status
        if (gameState.TeamScores.Any(score => score >= 6))
        {
            var winningTeam = gameState.TeamScores[0] >= 6 ? 1 : 2;
            DrawText(spriteBatch, $"Team {winningTeam} WINS!", x + 10, textY, Color.Green);
        }
        else
        {
            DrawText(spriteBatch, "First to 6 wins", x + 10, textY, Color.Gray);
        }
        textY += lineHeight * 2;

        // Current game info
        if (gameState.Phase == GamePhase.Playing)
        {
            DrawText(spriteBatch, "Current Turn:", x + 10, textY, Color.Yellow);
            textY += lineHeight;
            DrawText(spriteBatch, gameState.CurrentPlayer.Name, x + 10, textY, Color.White);
            textY += lineHeight;

            if (gameState.NextGameDoublePoints)
            {
                DrawText(spriteBatch, "DOUBLE POINTS!", x + 10, textY, Color.Red);
            }
        }
    }

    private void DrawGameLog(SpriteBatch spriteBatch, GameState gameState, int x, int y, int width)
    {
        // Background
        var logRect = new Rectangle(x, y, width, GameLogHeight);
        spriteBatch.Draw(pixelTexture, logRect, Color.Black * 0.7f);

        // Border
        DrawRectangleBorder(spriteBatch, logRect, Color.White, 2);

        // Title
        DrawText(spriteBatch, "GAME LOG", x + 10, y + 5, Color.Yellow);

        // Log entries (show last 8 entries)
        int startIndex = Math.Max(0, gameState.GameLog.Count - 8);
        int textY = y + 30;
        int lineHeight = 20;

        for (int i = startIndex; i < gameState.GameLog.Count; i++)
        {
            var entry = gameState.GameLog[i];
            DrawText(spriteBatch, entry, x + 10, textY, Color.White, 0.8f);
            textY += lineHeight;
        }
    }

    private void DrawPlayerAreas(SpriteBatch spriteBatch, GameState gameState, int screenWidth, int screenHeight)
    {
        var players = gameState.Players;

        // Bottom player (human)
        DrawPlayerArea(spriteBatch, players[0], screenWidth / 2 - 100, screenHeight - PlayerAreaHeight - GameLogHeight,
                      200, PlayerAreaHeight, gameState.CurrentPlayerIndex == 0);

        // Left player (bot)
        DrawPlayerArea(spriteBatch, players[1], 10, screenHeight / 2 - PlayerAreaHeight / 2,
                      150, PlayerAreaHeight, gameState.CurrentPlayerIndex == 1);

        // Top player (bot)
        DrawPlayerArea(spriteBatch, players[2], screenWidth / 2 - 100, 10,
                      200, PlayerAreaHeight, gameState.CurrentPlayerIndex == 2);

        // Right player (bot)
        DrawPlayerArea(spriteBatch, players[3], screenWidth - 160, screenHeight / 2 - PlayerAreaHeight / 2,
                      150, PlayerAreaHeight, gameState.CurrentPlayerIndex == 3);
    }

    private void DrawPlayerArea(SpriteBatch spriteBatch, Player player, int x, int y, int width, int height, bool isCurrentPlayer)
    {
        // Background
        var areaRect = new Rectangle(x, y, width, height);
        var bgColor = isCurrentPlayer ? Color.DarkBlue * 0.8f : Color.DarkGray * 0.5f;
        spriteBatch.Draw(pixelTexture, areaRect, bgColor);

        // Border
        var borderColor = isCurrentPlayer ? Color.Yellow : Color.Gray;
        var borderWidth = isCurrentPlayer ? 3 : 1;
        DrawRectangleBorder(spriteBatch, areaRect, borderColor, borderWidth);

        // Avatar
        var avatarTexture = player.Type == PlayerType.Human ? playerTexture : botTexture;
        var avatarSize = 40;
        var avatarRect = new Rectangle(x + 10, y + 10, avatarSize, avatarSize);
        spriteBatch.Draw(avatarTexture, avatarRect, Color.White);

        // Player info
        var textX = x + avatarSize + 20;
        var textY = y + 10;

        DrawText(spriteBatch, player.Name, textX, textY, Color.White);
        textY += 20;

        var handInfo = player.IsOut ? "OUT" : $"{player.Hand.Count} dominoes";
        var handColor = player.IsOut ? Color.Red : Color.White;
        DrawText(spriteBatch, handInfo, textX, textY, handColor);
        textY += 20;

        DrawText(spriteBatch, $"Team {player.TeamId + 1}", textX, textY, Color.Cyan);

        // Team indicator
        var teamColor = player.TeamId == 0 ? Color.Blue : Color.Red;
        var teamRect = new Rectangle(x + width - 20, y + 10, 10, 20);
        spriteBatch.Draw(pixelTexture, teamRect, teamColor);
    }

    private void DrawGameStatus(SpriteBatch spriteBatch, GameState gameState, int centerX, int y)
    {
        string statusText = "";
        Color statusColor = Color.White;

        switch (gameState.Phase)
        {
            case GamePhase.Setup:
                statusText = "Setting up game...";
                break;
            case GamePhase.Playing:
                if (gameState.CurrentPlayer.Type == PlayerType.Human)
                {
                    statusText = "Your turn - Click a domino to play";
                    statusColor = Color.Yellow;
                }
                else
                {
                    statusText = $"{gameState.CurrentPlayer.Name} is thinking...";
                    statusColor = Color.Cyan;
                }
                break;
            case GamePhase.GameOver:
                if (gameState.Winner != null)
                {
                    statusText = $"{gameState.Winner.Name} wins the game!";
                    statusColor = Color.Green;
                }
                else
                {
                    statusText = "Game blocked!";
                    statusColor = Color.Orange;
                }
                break;
            case GamePhase.MatchOver:
                var winningTeam = gameState.TeamScores[0] >= 6 ? 1 : 2;
                statusText = $"Team {winningTeam} wins the match!";
                statusColor = Color.Gold;
                break;
        }

        if (!string.IsNullOrEmpty(statusText))
        {
            var textSize = font.MeasureString(statusText);
            DrawText(spriteBatch, statusText, centerX - (int)textSize.X / 2, y, statusColor);
        }
    }

    public void DrawHumanHand(SpriteBatch spriteBatch, DominoRenderer dominoRenderer, Player humanPlayer, int screenWidth, int screenHeight)
    {
        if (humanPlayer.Hand.Count == 0) return;

        var dominoSize = dominoRenderer.GetDominoSize();
        var totalWidth = humanPlayer.Hand.Count * (dominoSize.X + 5) - 5;
        var startX = screenWidth / 2 - totalWidth / 2;
        var y = screenHeight - dominoSize.Y - 10;

        for (int i = 0; i < humanPlayer.Hand.Count; i++)
        {
            var domino = humanPlayer.Hand[i];
            var position = new Vector2(startX + i * (dominoSize.X + 5), y);
            dominoRenderer.DrawDomino(spriteBatch, domino, position);
        }
    }

    public int? GetClickedDominoIndex(Vector2 mousePosition, Player humanPlayer, int screenWidth, int screenHeight, DominoRenderer dominoRenderer)
    {
        if (humanPlayer.Hand.Count == 0) return null;

        var dominoSize = dominoRenderer.GetDominoSize();
        var totalWidth = humanPlayer.Hand.Count * (dominoSize.X + 5) - 5;
        var startX = screenWidth / 2 - totalWidth / 2;
        var y = screenHeight - dominoSize.Y - 10;

        for (int i = 0; i < humanPlayer.Hand.Count; i++)
        {
            var dominoRect = new Rectangle(
                (int)(startX + i * (dominoSize.X + 5)),
                (int)y,
                (int)dominoSize.X,
                (int)dominoSize.Y
            );

            if (dominoRect.Contains(mousePosition))
            {
                return i;
            }
        }

        return null;
    }

    private void DrawText(SpriteBatch spriteBatch, string text, int x, int y, Color color, float scale = 1.0f)
    {
        if (string.IsNullOrEmpty(text)) return;
        spriteBatch.DrawString(font, text, new Vector2(x, y), color, 0f, Vector2.Zero, scale, SpriteEffects.None, 0f);
    }

    private void DrawRectangleBorder(SpriteBatch spriteBatch, Rectangle rect, Color color, int thickness)
    {
        // Top
        spriteBatch.Draw(pixelTexture, new Rectangle(rect.X, rect.Y, rect.Width, thickness), color);
        // Bottom
        spriteBatch.Draw(pixelTexture, new Rectangle(rect.X, rect.Bottom - thickness, rect.Width, thickness), color);
        // Left
        spriteBatch.Draw(pixelTexture, new Rectangle(rect.X, rect.Y, thickness, rect.Height), color);
        // Right
        spriteBatch.Draw(pixelTexture, new Rectangle(rect.Right - thickness, rect.Y, thickness, rect.Height), color);
    }

    public void Dispose()
    {
        pixelTexture?.Dispose();
    }
}