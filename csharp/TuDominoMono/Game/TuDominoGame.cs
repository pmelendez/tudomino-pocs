using Microsoft.Xna.Framework;
using Microsoft.Xna.Framework.Graphics;
using Microsoft.Xna.Framework.Input;
using TuDominoMono.Rendering;

namespace TuDominoMono.Game;

public class TuDominoGame : Microsoft.Xna.Framework.Game
{
    private GraphicsDeviceManager graphics;
    private SpriteBatch spriteBatch;
    private GameState gameState;
    private DominoRenderer dominoRenderer;
    private UIRenderer uiRenderer;

    // Input handling
    private MouseState previousMouseState;
    private KeyboardState previousKeyboardState;
    private int? selectedDominoIndex;
    private bool waitingForBoardClick;

    // Bot timing
    private float botThinkTime = 1.5f; // Seconds
    private float botTimer;

    // Assets
    private SpriteFont gameFont;
    private Texture2D playerTexture;
    private Texture2D botTexture;

    // Screen dimensions
    private const int ScreenWidth = 1280;
    private const int ScreenHeight = 720;

    public TuDominoGame()
    {
        graphics = new GraphicsDeviceManager(this);
        Content.RootDirectory = "Content";
        IsMouseVisible = true;

        graphics.PreferredBackBufferWidth = ScreenWidth;
        graphics.PreferredBackBufferHeight = ScreenHeight;
    }

    protected override void Initialize()
    {
        gameState = new GameState();
        selectedDominoIndex = null;
        waitingForBoardClick = false;
        botTimer = 0f;

        base.Initialize();
    }

    protected override void LoadContent()
    {
        spriteBatch = new SpriteBatch(GraphicsDevice);

        // Load font
        gameFont = Content.Load<SpriteFont>("GameFont");

        // Create placeholder textures if not available
        playerTexture = CreatePlaceholderTexture(Color.Blue, 64, 64);
        botTexture = CreatePlaceholderTexture(Color.Red, 64, 64);

        // Try to load actual textures if they exist
        try
        {
            playerTexture = Content.Load<Texture2D>("player");
        }
        catch
        {
            // Keep placeholder
        }

        try
        {
            botTexture = Content.Load<Texture2D>("bot");
        }
        catch
        {
            // Keep placeholder
        }

        // Initialize renderers
        dominoRenderer = new DominoRenderer(GraphicsDevice);
        uiRenderer = new UIRenderer(GraphicsDevice, gameFont, playerTexture, botTexture);

        // Start the first game
        gameState.StartNewMatch();
    }

    private Texture2D CreatePlaceholderTexture(Color color, int width, int height)
    {
        var texture = new Texture2D(GraphicsDevice, width, height);
        var data = new Color[width * height];

        // Create a simple circle
        var center = new Vector2(width / 2f, height / 2f);
        var radius = Math.Min(width, height) / 2f - 2;

        for (int y = 0; y < height; y++)
        {
            for (int x = 0; x < width; x++)
            {
                var distance = Vector2.Distance(new Vector2(x, y), center);
                if (distance <= radius)
                {
                    data[y * width + x] = color;
                }
                else
                {
                    data[y * width + x] = Color.Transparent;
                }
            }
        }

        texture.SetData(data);
        return texture;
    }

    protected override void Update(GameTime gameTime)
    {
        var keyboardState = Keyboard.GetState();
        var mouseState = Mouse.GetState();

        // Exit on Escape
        if (keyboardState.IsKeyDown(Keys.Escape))
            Exit();

        // Handle input based on game phase
        switch (gameState.Phase)
        {
            case GamePhase.Playing:
                if (gameState.CurrentPlayer.Type == PlayerType.Human)
                {
                    HandleHumanTurn(mouseState);
                }
                else
                {
                    HandleBotTurn(gameTime);
                }
                break;

            case GamePhase.GameOver:
                HandleGameOver(keyboardState);
                break;

            case GamePhase.MatchOver:
                HandleMatchOver(keyboardState);
                break;
        }

        previousMouseState = mouseState;
        previousKeyboardState = keyboardState;

        base.Update(gameTime);
    }

    private void HandleHumanTurn(MouseState mouseState)
    {
        bool leftClick = mouseState.LeftButton == ButtonState.Pressed &&
                        previousMouseState.LeftButton == ButtonState.Released;
        bool rightClick = mouseState.RightButton == ButtonState.Pressed &&
                         previousMouseState.RightButton == ButtonState.Released;

        if (!waitingForBoardClick)
        {
            // Selecting a domino from hand
            if (leftClick)
            {
                var clickedIndex = uiRenderer.GetClickedDominoIndex(
                    mouseState.Position.ToVector2(),
                    gameState.CurrentPlayer,
                    ScreenWidth,
                    ScreenHeight,
                    dominoRenderer);

                if (clickedIndex.HasValue)
                {
                    selectedDominoIndex = clickedIndex.Value;
                    waitingForBoardClick = true;
                    gameState.AddToLog("Select where to play the domino (Left/Right click for sides)");
                }
            }

            // Pass turn
            if (rightClick)
            {
                if (Rules.IsPassValid(gameState, gameState.CurrentPlayer))
                {
                    gameState.PassTurn();
                }
                else
                {
                    gameState.AddToLog("Invalid pass - you have valid moves!");
                }
            }
        }
        else
        {
            // Placing the selected domino
            if (leftClick || rightClick)
            {
                if (selectedDominoIndex.HasValue)
                {
                    var domino = gameState.CurrentPlayer.Hand[selectedDominoIndex.Value];
                    bool onLeft = leftClick;

                    if (Rules.IsValidMove(gameState, gameState.CurrentPlayer, domino, onLeft))
                    {
                        gameState.PlayDomino(gameState.CurrentPlayer, domino, onLeft);
                        selectedDominoIndex = null;
                        waitingForBoardClick = false;
                    }
                    else
                    {
                        gameState.AddToLog("Invalid move! Try again.");
                    }
                }
            }

            // Cancel selection
            if (mouseState.MiddleButton == ButtonState.Pressed &&
                previousMouseState.MiddleButton == ButtonState.Released)
            {
                selectedDominoIndex = null;
                waitingForBoardClick = false;
                gameState.AddToLog("Selection cancelled");
            }
        }
    }

    private void HandleBotTurn(GameTime gameTime)
    {
        botTimer += (float)gameTime.ElapsedGameTime.TotalSeconds;

        if (botTimer >= botThinkTime)
        {
            var bot = gameState.CurrentPlayer;
            var (domino, onLeft, shouldPass) = BotAI.CalculateMove(gameState, bot);

            if (shouldPass)
            {
                gameState.PassTurn();
            }
            else if (domino != null)
            {
                var thought = BotAI.GetBotThought(gameState, bot, domino, shouldPass);
                gameState.AddToLog(thought);
                gameState.PlayDomino(bot, domino, onLeft);
            }

            botTimer = 0f;
        }
    }

    private void HandleGameOver(KeyboardState keyboardState)
    {
        bool spacePressed = keyboardState.IsKeyDown(Keys.Space) &&
                           !previousKeyboardState.IsKeyDown(Keys.Space);

        if (spacePressed)
        {
            if (gameState.TeamScores.Any(score => score >= 6))
            {
                gameState.Phase = GamePhase.MatchOver;
            }
            else
            {
                gameState.StartNewGame();
            }
        }
    }

    private void HandleMatchOver(KeyboardState keyboardState)
    {
        bool spacePressed = keyboardState.IsKeyDown(Keys.Space) &&
                           !previousKeyboardState.IsKeyDown(Keys.Space);

        if (spacePressed)
        {
            gameState.StartNewMatch();
        }
    }

    protected override void Draw(GameTime gameTime)
    {
        GraphicsDevice.Clear(new Color(34, 139, 34)); // Forest green background

        spriteBatch.Begin();

        // Draw domino chain in center
        DrawDominoChain();

        // Draw UI
        uiRenderer.DrawUI(spriteBatch, gameState, ScreenWidth, ScreenHeight);

        // Draw human player's hand
        if (gameState.Players[0].Type == PlayerType.Human)
        {
            uiRenderer.DrawHumanHand(spriteBatch, dominoRenderer, gameState.Players[0], ScreenWidth, ScreenHeight);

            // Highlight selected domino
            if (selectedDominoIndex.HasValue && waitingForBoardClick)
            {
                DrawSelectedDominoHighlight();
            }
        }

        // Draw game phase specific overlays
        DrawGamePhaseOverlay();

        spriteBatch.End();

        base.Draw(gameTime);
    }

    private void DrawDominoChain()
    {
        if (gameState.DominoChain.Count == 0) return;

        // Calculate chain layout
        var startPosition = new Vector2(400, 300); // Center-ish area
        dominoRenderer.DrawDominoChain(spriteBatch, gameState.DominoChain, startPosition);

        // Draw connection indicators if human is selecting a play position
        if (waitingForBoardClick && selectedDominoIndex.HasValue)
        {
            DrawPlayPositionIndicators(startPosition);
        }
    }

    private void DrawPlayPositionIndicators(Vector2 chainStartPosition)
    {
        // Draw indicators showing where the selected domino can be played
        var pixelTexture = new Texture2D(GraphicsDevice, 1, 1);
        pixelTexture.SetData(new[] { Color.White });

        // Left end indicator
        var leftIndicator = new Rectangle((int)chainStartPosition.X - 30, (int)chainStartPosition.Y + 50, 20, 20);
        spriteBatch.Draw(pixelTexture, leftIndicator, Color.Yellow * 0.8f);

        // Right end indicator
        var dominoWidth = dominoRenderer.GetDominoSize().X;
        var chainWidth = gameState.DominoChain.Count * (dominoWidth + 5);
        var rightIndicator = new Rectangle((int)chainStartPosition.X + (int)chainWidth + 10, (int)chainStartPosition.Y + 50, 20, 20);
        spriteBatch.Draw(pixelTexture, rightIndicator, Color.Yellow * 0.8f);

        pixelTexture.Dispose();
    }

    private void DrawSelectedDominoHighlight()
    {
        if (!selectedDominoIndex.HasValue) return;

        var dominoSize = dominoRenderer.GetDominoSize();
        var totalWidth = gameState.CurrentPlayer.Hand.Count * (dominoSize.X + 5) - 5;
        var startX = ScreenWidth / 2 - totalWidth / 2;
        var y = ScreenHeight - dominoSize.Y - 10;

        var highlightRect = new Rectangle(
            (int)(startX + selectedDominoIndex.Value * (dominoSize.X + 5) - 2),
            (int)y - 2,
            (int)dominoSize.X + 4,
            (int)dominoSize.Y + 4
        );

        var pixelTexture = new Texture2D(GraphicsDevice, 1, 1);
        pixelTexture.SetData(new[] { Color.White });
        spriteBatch.Draw(pixelTexture, highlightRect, Color.Yellow * 0.7f);
        pixelTexture.Dispose();
    }

    private void DrawGamePhaseOverlay()
    {
        string overlayText = "";
        Color overlayColor = Color.White;

        switch (gameState.Phase)
        {
            case GamePhase.GameOver:
                overlayText = "Press SPACE to continue";
                overlayColor = Color.Yellow;
                break;
            case GamePhase.MatchOver:
                overlayText = "Press SPACE to start new match";
                overlayColor = Color.Gold;
                break;
        }

        if (!string.IsNullOrEmpty(overlayText))
        {
            var textSize = gameFont.MeasureString(overlayText);
            var position = new Vector2(
                ScreenWidth / 2 - textSize.X / 2,
                ScreenHeight - 100
            );

            // Semi-transparent background
            var bgRect = new Rectangle(
                (int)position.X - 10,
                (int)position.Y - 5,
                (int)textSize.X + 20,
                (int)textSize.Y + 10
            );

            var pixelTexture = new Texture2D(GraphicsDevice, 1, 1);
            pixelTexture.SetData(new[] { Color.White });
            spriteBatch.Draw(pixelTexture, bgRect, Color.Black * 0.7f);

            spriteBatch.DrawString(gameFont, overlayText, position, overlayColor);
            pixelTexture.Dispose();
        }

        // Controls help
        if (gameState.Phase == GamePhase.Playing && gameState.CurrentPlayer.Type == PlayerType.Human)
        {
            var helpText = waitingForBoardClick
                ? "Left Click: Play on left | Right Click: Play on right | Middle Click: Cancel"
                : "Left Click: Select domino | Right Click: Pass turn";

            var helpSize = gameFont.MeasureString(helpText);
            var helpPosition = new Vector2(10, ScreenHeight - 30);

            spriteBatch.DrawString(gameFont, helpText, helpPosition, Color.White * 0.8f, 0f, Vector2.Zero, 0.8f, SpriteEffects.None, 0f);
        }
    }

    protected override void UnloadContent()
    {
        dominoRenderer?.Dispose();
        uiRenderer?.Dispose();
        playerTexture?.Dispose();
        botTexture?.Dispose();
        base.UnloadContent();
    }
}