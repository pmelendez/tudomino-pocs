namespace TuDominoMono.Game;

public static class BotAI
{
    private static readonly Random random = new Random();

    public static (Domino? domino, bool onLeft, bool shouldPass) CalculateMove(GameState gameState, Player bot)
    {
        if (bot.Type != PlayerType.Bot)
            throw new ArgumentException("Player must be a bot");

        if (bot.IsOut)
            return (null, false, false);

        var validMoves = Rules.GetValidMoves(gameState, bot);

        if (validMoves.Count == 0)
        {
            return (null, false, true); // Must pass
        }

        // Simple AI strategy:
        // 1. Prefer doubles (they can't be blocked on one end)
        // 2. Among doubles, prefer higher value
        // 3. Among non-doubles, prefer higher pip count
        // 4. Add some randomness to make it interesting

        var bestMove = validMoves
            .OrderByDescending(move => move.domino.IsDouble ? 1 : 0) // Doubles first
            .ThenByDescending(move => move.domino.IsDouble ? move.domino.Left : 0) // Higher double value
            .ThenByDescending(move => move.domino.TotalPips) // Higher pip count
            .ThenBy(move => random.Next()) // Random tiebreaker
            .First();

        return (bestMove.domino, bestMove.onLeft, false);
    }

    public static bool ShouldPlayAggressively(GameState gameState, Player bot)
    {
        // Play more aggressively if:
        // 1. Bot has many high-value dominoes
        // 2. Opposing team is close to winning
        // 3. Bot's team is behind

        var opposingTeam = bot.TeamId == 0 ? 1 : 0;
        var isOpposingTeamWinning = gameState.TeamScores[opposingTeam] > gameState.TeamScores[bot.TeamId];
        var isOpposingTeamClose = gameState.TeamScores[opposingTeam] >= 4;

        var averagePipValue = bot.Hand.Count > 0 ? bot.Hand.Average(d => d.TotalPips) : 0;
        var hasHighValueDominoes = averagePipValue > 8;

        return isOpposingTeamWinning || isOpposingTeamClose || hasHighValueDominoes;
    }

    public static Domino? SelectDominoToPlay(List<(Domino domino, bool onLeft)> validMoves, bool playAggressively)
    {
        if (validMoves.Count == 0)
            return null;

        if (playAggressively)
        {
            // When playing aggressively, prefer high-value dominoes
            return validMoves
                .OrderByDescending(move => move.domino.TotalPips)
                .ThenByDescending(move => move.domino.IsDouble ? 1 : 0)
                .First().domino;
        }
        else
        {
            // When playing conservatively, prefer doubles and medium values
            return validMoves
                .OrderByDescending(move => move.domino.IsDouble ? 1 : 0)
                .ThenBy(move => Math.Abs(move.domino.TotalPips - 6)) // Prefer medium values
                .ThenBy(move => random.Next())
                .First().domino;
        }
    }

    public static bool ShouldBlock(GameState gameState, Player bot, Domino domino)
    {
        // Try to block if the domino creates an end that opponents are unlikely to have
        // This is a simple heuristic - count how many of each pip value are already played

        var playedPips = new int[7];
        foreach (var playedDomino in gameState.DominoChain)
        {
            playedPips[playedDomino.Left]++;
            playedPips[playedDomino.Right]++;
        }

        // Also count pips in bot's hand
        foreach (var handDomino in bot.Hand)
        {
            playedPips[handDomino.Left]++;
            playedPips[handDomino.Right]++;
        }

        // If a pip value has been played/held frequently, it's likely opponents don't have it
        var leftValue = domino.Left;
        var rightValue = domino.Right;

        return playedPips[leftValue] >= 5 || playedPips[rightValue] >= 5;
    }

    public static string GetBotThought(GameState gameState, Player bot, Domino? selectedDomino, bool shouldPass)
    {
        if (shouldPass)
        {
            return $"{bot.Name} thinks: I have no valid moves, must pass.";
        }

        if (selectedDomino == null)
        {
            return $"{bot.Name} thinks: Something went wrong with my calculations.";
        }

        var validMoves = Rules.GetValidMoves(gameState, bot);
        var isAggressive = ShouldPlayAggressively(gameState, bot);

        if (selectedDomino.IsDouble)
        {
            return $"{bot.Name} thinks: Playing double-{selectedDomino.Left} - good strategic move!";
        }

        if (validMoves.Count == 1)
        {
            return $"{bot.Name} thinks: Only one move available, playing {selectedDomino}.";
        }

        if (isAggressive)
        {
            return $"{bot.Name} thinks: Playing aggressively with {selectedDomino} ({selectedDomino.TotalPips} pips).";
        }

        return $"{bot.Name} thinks: {selectedDomino} looks like a good move.";
    }
}