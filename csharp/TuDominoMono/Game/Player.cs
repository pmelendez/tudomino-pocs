using Microsoft.Xna.Framework;

namespace TuDominoMono.Game;

public enum PlayerType
{
    Human,
    Bot
}

public class Player
{
    public int Id { get; }
    public string Name { get; }
    public PlayerType Type { get; }
    public List<Domino> Hand { get; }
    public bool IsOut { get; set; }
    public int TeamId { get; }

    public Player(int id, string name, PlayerType type, int teamId)
    {
        Id = id;
        Name = name;
        Type = type;
        TeamId = teamId;
        Hand = new List<Domino>();
        IsOut = false;
    }

    public void AddDomino(Domino domino)
    {
        Hand.Add(domino);
    }

    public bool RemoveDomino(Domino domino)
    {
        return Hand.Remove(domino);
    }

    public bool HasDomino(Domino domino)
    {
        return Hand.Contains(domino);
    }

    public bool HasDouble(int value)
    {
        return Hand.Any(d => d.IsDouble && d.Left == value);
    }

    public Domino? GetDouble(int value)
    {
        return Hand.FirstOrDefault(d => d.IsDouble && d.Left == value);
    }

    public List<Domino> GetValidMoves(int leftEnd, int rightEnd)
    {
        if (IsOut) return new List<Domino>();

        var validMoves = new List<Domino>();

        foreach (var domino in Hand)
        {
            if (domino.CanConnectTo(leftEnd) || domino.CanConnectTo(rightEnd))
            {
                validMoves.Add(domino);
            }
        }

        return validMoves;
    }

    public void Pass()
    {
        IsOut = true;
    }

    public void Reset()
    {
        Hand.Clear();
        IsOut = false;
    }

    public int CalculatePipCount()
    {
        return Hand.Sum(d => d.TotalPips);
    }

    public override string ToString()
    {
        return $"{Name} (Team {TeamId + 1}) - {Hand.Count} dominoes";
    }
}