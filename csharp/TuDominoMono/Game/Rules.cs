namespace TuDominoMono.Game;

public static class Rules
{
    public static bool IsValidMove(GameState gameState, Player player, Domino domino, bool onLeft)
    {
        // Player must be current player
        if (player != gameState.CurrentPlayer)
            return false;

        // Player must not be out
        if (player.IsOut)
            return false;

        // Player must have the domino
        if (!player.Hand.Contains(domino))
            return false;

        // First move must be double-6
        if (gameState.DominoChain.Count == 0)
        {
            return domino.IsDouble && domino.Left == 6;
        }

        // Subsequent moves must connect properly
        if (onLeft)
        {
            return domino.CanConnectTo(gameState.LeftEnd);
        }
        else
        {
            return domino.CanConnectTo(gameState.RightEnd);
        }
    }

    public static bool CanPlayerPlay(GameState gameState, Player player)
    {
        if (player.IsOut)
            return false;

        if (gameState.DominoChain.Count == 0)
        {
            return player.HasDouble(6);
        }

        var validMoves = player.GetValidMoves(gameState.LeftEnd, gameState.RightEnd);
        return validMoves.Count > 0;
    }

    public static bool MustPlayerPass(GameState gameState, Player player)
    {
        return !CanPlayerPlay(gameState, player);
    }

    public static bool IsGameOver(GameState gameState)
    {
        // Someone played all their dominoes
        if (gameState.Players.Any(p => p.Hand.Count == 0))
            return true;

        // Game is blocked
        if (gameState.IsBlocked)
            return true;

        // All players are out except one, and that player can't play
        var activePlayers = gameState.Players.Where(p => !p.IsOut).ToList();
        if (activePlayers.Count == 1)
        {
            return !CanPlayerPlay(gameState, activePlayers[0]);
        }

        return false;
    }

    public static bool IsMatchOver(GameState gameState)
    {
        return gameState.TeamScores.Any(score => score >= 6);
    }

    public static int GetWinningTeam(GameState gameState)
    {
        for (int i = 0; i < gameState.TeamScores.Length; i++)
        {
            if (gameState.TeamScores[i] >= 6)
                return i;
        }
        return -1;
    }

    public static List<(Domino domino, bool onLeft)> GetValidMoves(GameState gameState, Player player)
    {
        var moves = new List<(Domino domino, bool onLeft)>();

        if (!CanPlayerPlay(gameState, player))
            return moves;

        if (gameState.DominoChain.Count == 0)
        {
            // First move must be double-6
            var double6 = player.GetDouble(6);
            if (double6 != null)
            {
                moves.Add((double6, false)); // Side doesn't matter for first move
            }
            return moves;
        }

        foreach (var domino in player.Hand)
        {
            if (domino.CanConnectTo(gameState.LeftEnd))
            {
                moves.Add((domino, true));
            }
            if (domino.CanConnectTo(gameState.RightEnd))
            {
                moves.Add((domino, false));
            }
        }

        return moves;
    }

    /// <summary>
    /// Validates that a pass is legal (player has no valid moves)
    /// </summary>
    public static bool IsPassValid(GameState gameState, Player player)
    {
        return MustPlayerPass(gameState, player);
    }

    /// <summary>
    /// Check if making an illegal move results in automatic loss
    /// </summary>
    public static bool IsIllegalMoveAutoLoss(GameState gameState, Player player, Domino domino, bool onLeft)
    {
        // Playing when you could pass but have valid moves is not auto-loss
        // Auto-loss occurs when:
        // 1. Playing a domino you don't have
        // 2. Playing to an end that doesn't match
        // 3. Passing when you have valid moves (unnecessary pass)

        if (!player.Hand.Contains(domino))
            return true;

        if (!IsValidMove(gameState, player, domino, onLeft))
            return true;

        return false;
    }

    /// <summary>
    /// Check if an unnecessary pass results in automatic loss
    /// </summary>
    public static bool IsUnnecessaryPassAutoLoss(GameState gameState, Player player)
    {
        return CanPlayerPlay(gameState, player);
    }
}