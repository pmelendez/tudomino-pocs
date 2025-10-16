using Microsoft.Xna.Framework;

namespace TuDominoMono.Game;

public enum GamePhase
{
    Setup,
    Playing,
    GameOver,
    MatchOver
}

public class GameState
{
    public List<Player> Players { get; }
    public List<Domino> DominoChain { get; }
    public List<Domino> RemainingDominoes { get; }
    public int CurrentPlayerIndex { get; set; }
    public GamePhase Phase { get; set; }
    public int[] TeamScores { get; }
    public List<string> GameLog { get; }
    public bool IsBlocked { get; set; }
    public Player? Winner { get; set; }
    public int WinningTeam { get; set; }
    public bool NextGameDoublePoints { get; set; }

    public Player CurrentPlayer => Players[CurrentPlayerIndex];
    public int LeftEnd => DominoChain.Count == 0 ? -1 : DominoChain.First().GetLeftValue();
    public int RightEnd => DominoChain.Count == 0 ? -1 : DominoChain.Last().GetRightValue();

    public GameState()
    {
        Players = new List<Player>
        {
            new Player(0, "Human", PlayerType.Human, 0),
            new Player(1, "Bot 1", PlayerType.Bot, 1),
            new Player(2, "Bot 2", PlayerType.Bot, 0),
            new Player(3, "Bot 3", PlayerType.Bot, 1)
        };

        DominoChain = new List<Domino>();
        RemainingDominoes = CreateDominoSet();
        TeamScores = new int[2];
        GameLog = new List<string>();
        Phase = GamePhase.Setup;
        CurrentPlayerIndex = 0;
        IsBlocked = false;
        WinningTeam = -1;
        NextGameDoublePoints = false;
    }

    private List<Domino> CreateDominoSet()
    {
        var dominoes = new List<Domino>();
        for (int i = 0; i <= 6; i++)
        {
            for (int j = i; j <= 6; j++)
            {
                dominoes.Add(new Domino(i, j));
            }
        }
        return dominoes;
    }

    public void DealDominoes()
    {
        var random = new Random();
        var shuffledDominoes = RemainingDominoes.OrderBy(x => random.Next()).ToList();

        // Each player gets 7 dominoes
        for (int i = 0; i < 7; i++)
        {
            foreach (var player in Players)
            {
                if (shuffledDominoes.Count > 0)
                {
                    var domino = shuffledDominoes[0];
                    shuffledDominoes.RemoveAt(0);
                    player.AddDomino(domino);
                }
            }
        }

        RemainingDominoes.Clear();
        RemainingDominoes.AddRange(shuffledDominoes);

        // Find who has double-6 and set them as current player
        for (int i = 0; i < Players.Count; i++)
        {
            if (Players[i].HasDouble(6))
            {
                CurrentPlayerIndex = i;
                break;
            }
        }

        Phase = GamePhase.Playing;
        AddToLog($"{CurrentPlayer.Name} has double-6 and goes first!");
    }

    public bool PlayDomino(Player player, Domino domino, bool onLeft)
    {
        if (player != CurrentPlayer || !player.Hand.Contains(domino))
            return false;

        // First move must be double-6
        if (DominoChain.Count == 0)
        {
            if (!domino.IsDouble || domino.Left != 6)
                return false;

            DominoChain.Add(domino);
            player.RemoveDomino(domino);
            AddToLog($"{player.Name} plays {domino}");
        }
        else
        {
            // Validate the move
            if (onLeft)
            {
                if (!domino.CanConnectTo(LeftEnd))
                    return false;

                // Orient domino correctly
                if (domino.GetRightValue() != LeftEnd)
                    domino.Flip();

                DominoChain.Insert(0, domino);
            }
            else
            {
                if (!domino.CanConnectTo(RightEnd))
                    return false;

                // Orient domino correctly
                if (domino.GetLeftValue() != RightEnd)
                    domino.Flip();

                DominoChain.Add(domino);
            }

            player.RemoveDomino(domino);
            AddToLog($"{player.Name} plays {domino} on {(onLeft ? "left" : "right")}");
        }

        // Check for win
        if (player.Hand.Count == 0)
        {
            Winner = player;
            Phase = GamePhase.GameOver;
            int points = NextGameDoublePoints ? 2 : 1;
            TeamScores[player.TeamId] += points;
            AddToLog($"{player.Name} wins! Team {player.TeamId + 1} gets {points} point(s)");

            if (TeamScores[player.TeamId] >= 6)
            {
                Phase = GamePhase.MatchOver;
                AddToLog($"Team {player.TeamId + 1} wins the match!");
            }
            return true;
        }

        NextPlayer();
        return true;
    }

    public void PassTurn()
    {
        CurrentPlayer.Pass();
        AddToLog($"{CurrentPlayer.Name} passes and is OUT!");
        NextPlayer();
        CheckForBlockedGame();
    }

    private void NextPlayer()
    {
        int attempts = 0;
        do
        {
            CurrentPlayerIndex = (CurrentPlayerIndex + 1) % Players.Count;
            attempts++;
        } while (CurrentPlayer.IsOut && attempts < Players.Count);

        if (attempts >= Players.Count)
        {
            // All players are out, game is blocked
            CheckForBlockedGame();
        }
    }

    private void CheckForBlockedGame()
    {
        var activePlayers = Players.Where(p => !p.IsOut).ToList();

        if (activePlayers.Count == 0 || !activePlayers.Any(p => p.GetValidMoves(LeftEnd, RightEnd).Count > 0))
        {
            IsBlocked = true;
            Phase = GamePhase.GameOver;

            // Find team with lowest pip count
            var team0Pips = Players.Where(p => p.TeamId == 0).Sum(p => p.CalculatePipCount());
            var team1Pips = Players.Where(p => p.TeamId == 1).Sum(p => p.CalculatePipCount());

            AddToLog($"Game blocked! Team 1: {team0Pips} pips, Team 2: {team1Pips} pips");

            if (team0Pips < team1Pips)
            {
                WinningTeam = 0;
                int points = NextGameDoublePoints ? 2 : 1;
                TeamScores[0] += points;
                AddToLog($"Team 1 wins with fewer pips! Gets {points} point(s)");
            }
            else if (team1Pips < team0Pips)
            {
                WinningTeam = 1;
                int points = NextGameDoublePoints ? 2 : 1;
                TeamScores[1] += points;
                AddToLog($"Team 2 wins with fewer pips! Gets {points} point(s)");
            }
            else
            {
                AddToLog("Tie game! Next game is worth 2 points");
                NextGameDoublePoints = true;
            }

            if (WinningTeam >= 0 && TeamScores[WinningTeam] >= 6)
            {
                Phase = GamePhase.MatchOver;
                AddToLog($"Team {WinningTeam + 1} wins the match!");
            }
        }
    }

    public void StartNewGame()
    {
        // Reset players
        foreach (var player in Players)
        {
            player.Reset();
        }

        // Reset game state
        DominoChain.Clear();
        RemainingDominoes.Clear();
        RemainingDominoes.AddRange(CreateDominoSet());
        IsBlocked = false;
        Winner = null;
        WinningTeam = -1;

        // Don't reset NextGameDoublePoints here - it carries over

        DealDominoes();
        AddToLog("New game started!");
    }

    public void StartNewMatch()
    {
        TeamScores[0] = 0;
        TeamScores[1] = 0;
        NextGameDoublePoints = false;
        AddToLog("New match started!");
        StartNewGame();
    }

    public void AddToLog(string message)
    {
        GameLog.Add(message);
        if (GameLog.Count > 50) // Keep log manageable
        {
            GameLog.RemoveAt(0);
        }
    }
}