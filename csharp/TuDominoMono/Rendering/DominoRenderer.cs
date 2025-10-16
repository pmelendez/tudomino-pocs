using Microsoft.Xna.Framework;
using Microsoft.Xna.Framework.Graphics;
using TuDominoMono.Game;

namespace TuDominoMono.Rendering;

public class DominoRenderer
{
    private readonly GraphicsDevice graphicsDevice;
    private readonly Dictionary<string, Texture2D> dominoTextures;
    private readonly int dominoWidth = 60;
    private readonly int dominoHeight = 120;
    private readonly Color dominoColor = new Color(245, 245, 220); // Cream color
    private readonly Color pipColor = Color.Black;
    private readonly Color borderColor = Color.DarkGray;

    public DominoRenderer(GraphicsDevice graphicsDevice)
    {
        this.graphicsDevice = graphicsDevice;
        dominoTextures = new Dictionary<string, Texture2D>();
        GenerateAllDominoTextures();
    }

    private void GenerateAllDominoTextures()
    {
        // Generate textures for all possible dominoes (0-0 to 6-6)
        for (int i = 0; i <= 6; i++)
        {
            for (int j = i; j <= 6; j++)
            {
                var key = GetDominoKey(i, j);
                dominoTextures[key] = GenerateDominoTexture(i, j, false);

                // Also generate rotated version for horizontal dominoes
                var rotatedKey = GetDominoKey(i, j) + "_rotated";
                dominoTextures[rotatedKey] = GenerateDominoTexture(i, j, true);
            }
        }

        // Generate back texture for hidden dominoes
        dominoTextures["back"] = GenerateBackTexture(false);
        dominoTextures["back_rotated"] = GenerateBackTexture(true);
    }

    private string GetDominoKey(int left, int right)
    {
        return $"{Math.Min(left, right)}_{Math.Max(left, right)}";
    }

    private Texture2D GenerateDominoTexture(int leftPips, int rightPips, bool rotated)
    {
        int width = rotated ? dominoHeight : dominoWidth;
        int height = rotated ? dominoWidth : dominoHeight;

        var renderTarget = new RenderTarget2D(graphicsDevice, width, height);
        var spriteBatch = new SpriteBatch(graphicsDevice);

        graphicsDevice.SetRenderTarget(renderTarget);
        graphicsDevice.Clear(Color.Transparent);

        spriteBatch.Begin();

        // Draw domino background with rounded corners (simplified as rectangle)
        var pixelTexture = CreatePixelTexture();
        var dominoRect = new Rectangle(2, 2, width - 4, height - 4);
        spriteBatch.Draw(pixelTexture, dominoRect, dominoColor);

        // Draw border
        spriteBatch.Draw(pixelTexture, new Rectangle(0, 0, width, 2), borderColor); // Top
        spriteBatch.Draw(pixelTexture, new Rectangle(0, height - 2, width, 2), borderColor); // Bottom
        spriteBatch.Draw(pixelTexture, new Rectangle(0, 0, 2, height), borderColor); // Left
        spriteBatch.Draw(pixelTexture, new Rectangle(width - 2, 0, 2, height), borderColor); // Right

        // Draw center line
        if (rotated)
        {
            int centerX = width / 2;
            spriteBatch.Draw(pixelTexture, new Rectangle(centerX - 1, 2, 2, height - 4), borderColor);
        }
        else
        {
            int centerY = height / 2;
            spriteBatch.Draw(pixelTexture, new Rectangle(2, centerY - 1, width - 4, 2), borderColor);
        }

        // Draw pips
        if (rotated)
        {
            DrawPips(spriteBatch, pixelTexture, leftPips, new Rectangle(2, 2, width / 2 - 1, height - 4));
            DrawPips(spriteBatch, pixelTexture, rightPips, new Rectangle(width / 2 + 1, 2, width / 2 - 3, height - 4));
        }
        else
        {
            DrawPips(spriteBatch, pixelTexture, leftPips, new Rectangle(2, 2, width - 4, height / 2 - 1));
            DrawPips(spriteBatch, pixelTexture, rightPips, new Rectangle(2, height / 2 + 1, width - 4, height / 2 - 3));
        }

        spriteBatch.End();

        graphicsDevice.SetRenderTarget(null);
        return renderTarget;
    }

    private Texture2D GenerateBackTexture(bool rotated)
    {
        int width = rotated ? dominoHeight : dominoWidth;
        int height = rotated ? dominoWidth : dominoHeight;

        var renderTarget = new RenderTarget2D(graphicsDevice, width, height);
        var spriteBatch = new SpriteBatch(graphicsDevice);

        graphicsDevice.SetRenderTarget(renderTarget);
        graphicsDevice.Clear(Color.Transparent);

        spriteBatch.Begin();

        var pixelTexture = CreatePixelTexture();

        // Draw domino background
        var dominoRect = new Rectangle(2, 2, width - 4, height - 4);
        spriteBatch.Draw(pixelTexture, dominoRect, Color.DarkBlue);

        // Draw border
        spriteBatch.Draw(pixelTexture, new Rectangle(0, 0, width, 2), borderColor);
        spriteBatch.Draw(pixelTexture, new Rectangle(0, height - 2, width, 2), borderColor);
        spriteBatch.Draw(pixelTexture, new Rectangle(0, 0, 2, height), borderColor);
        spriteBatch.Draw(pixelTexture, new Rectangle(width - 2, 0, 2, height), borderColor);

        // Draw pattern (simple cross-hatch)
        for (int i = 8; i < width - 8; i += 8)
        {
            spriteBatch.Draw(pixelTexture, new Rectangle(i, 8, 1, height - 16), Color.LightBlue);
        }
        for (int i = 8; i < height - 8; i += 8)
        {
            spriteBatch.Draw(pixelTexture, new Rectangle(8, i, width - 16, 1), Color.LightBlue);
        }

        spriteBatch.End();

        graphicsDevice.SetRenderTarget(null);
        return renderTarget;
    }

    private void DrawPips(SpriteBatch spriteBatch, Texture2D pixelTexture, int pipCount, Rectangle area)
    {
        if (pipCount == 0) return;

        int pipSize = 6;
        var pipPositions = GetPipPositions(pipCount, area, pipSize);

        foreach (var position in pipPositions)
        {
            var pipRect = new Rectangle(position.X - pipSize / 2, position.Y - pipSize / 2, pipSize, pipSize);
            spriteBatch.Draw(pixelTexture, pipRect, pipColor);
        }
    }

    private List<Point> GetPipPositions(int pipCount, Rectangle area, int pipSize)
    {
        var positions = new List<Point>();
        int centerX = area.X + area.Width / 2;
        int centerY = area.Y + area.Height / 2;
        int quarterX = area.X + area.Width / 4;
        int threeQuarterX = area.X + 3 * area.Width / 4;
        int quarterY = area.Y + area.Height / 4;
        int threeQuarterY = area.Y + 3 * area.Height / 4;

        switch (pipCount)
        {
            case 1:
                positions.Add(new Point(centerX, centerY));
                break;
            case 2:
                positions.Add(new Point(quarterX, quarterY));
                positions.Add(new Point(threeQuarterX, threeQuarterY));
                break;
            case 3:
                positions.Add(new Point(quarterX, quarterY));
                positions.Add(new Point(centerX, centerY));
                positions.Add(new Point(threeQuarterX, threeQuarterY));
                break;
            case 4:
                positions.Add(new Point(quarterX, quarterY));
                positions.Add(new Point(threeQuarterX, quarterY));
                positions.Add(new Point(quarterX, threeQuarterY));
                positions.Add(new Point(threeQuarterX, threeQuarterY));
                break;
            case 5:
                positions.Add(new Point(quarterX, quarterY));
                positions.Add(new Point(threeQuarterX, quarterY));
                positions.Add(new Point(centerX, centerY));
                positions.Add(new Point(quarterX, threeQuarterY));
                positions.Add(new Point(threeQuarterX, threeQuarterY));
                break;
            case 6:
                positions.Add(new Point(quarterX, area.Y + area.Height / 6));
                positions.Add(new Point(threeQuarterX, area.Y + area.Height / 6));
                positions.Add(new Point(quarterX, centerY));
                positions.Add(new Point(threeQuarterX, centerY));
                positions.Add(new Point(quarterX, area.Y + 5 * area.Height / 6));
                positions.Add(new Point(threeQuarterX, area.Y + 5 * area.Height / 6));
                break;
        }

        return positions;
    }

    private Texture2D CreatePixelTexture()
    {
        var texture = new Texture2D(graphicsDevice, 1, 1);
        texture.SetData(new[] { Color.White });
        return texture;
    }

    public void DrawDomino(SpriteBatch spriteBatch, Domino domino, Vector2 position, bool rotated = false, bool showBack = false)
    {
        string key;
        if (showBack)
        {
            key = rotated ? "back_rotated" : "back";
        }
        else
        {
            key = GetDominoKey(domino.Left, domino.Right);
            if (rotated) key += "_rotated";
        }

        if (dominoTextures.ContainsKey(key))
        {
            spriteBatch.Draw(dominoTextures[key], position, Color.White);
        }
    }

    public void DrawDominoChain(SpriteBatch spriteBatch, List<Domino> chain, Vector2 startPosition)
    {
        if (chain.Count == 0) return;

        Vector2 currentPos = startPosition;
        bool horizontal = true;

        for (int i = 0; i < chain.Count; i++)
        {
            var domino = chain[i];
            DrawDomino(spriteBatch, domino, currentPos, horizontal);

            // Move to next position
            if (horizontal)
            {
                currentPos.X += dominoHeight + 5; // Small gap between dominoes
            }
            else
            {
                currentPos.Y += dominoHeight + 5;
            }

            // Simple wrapping logic (can be improved)
            if (currentPos.X > 1000)
            {
                currentPos.X = startPosition.X;
                currentPos.Y += dominoWidth + 10;
            }
        }
    }

    public Rectangle GetDominoBounds(Vector2 position, bool rotated = false)
    {
        if (rotated)
        {
            return new Rectangle((int)position.X, (int)position.Y, dominoHeight, dominoWidth);
        }
        else
        {
            return new Rectangle((int)position.X, (int)position.Y, dominoWidth, dominoHeight);
        }
    }

    public Vector2 GetDominoSize(bool rotated = false)
    {
        if (rotated)
        {
            return new Vector2(dominoHeight, dominoWidth);
        }
        else
        {
            return new Vector2(dominoWidth, dominoHeight);
        }
    }

    public void Dispose()
    {
        foreach (var texture in dominoTextures.Values)
        {
            texture?.Dispose();
        }
        dominoTextures.Clear();
    }
}