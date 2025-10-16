using Microsoft.Xna.Framework;

namespace TuDominoMono.Game;

public class Domino
{
    public int Left { get; }
    public int Right { get; }
    public bool IsDouble => Left == Right;
    public int TotalPips => Left + Right;
    public bool IsFlipped { get; set; }

    public Domino(int left, int right)
    {
        Left = left;
        Right = right;
        IsFlipped = false;
    }

    public int GetLeftValue() => IsFlipped ? Right : Left;
    public int GetRightValue() => IsFlipped ? Left : Right;

    public void Flip()
    {
        IsFlipped = !IsFlipped;
    }

    public bool CanConnectTo(int value)
    {
        return Left == value || Right == value;
    }

    public int GetOtherValue(int value)
    {
        if (Left == value) return Right;
        if (Right == value) return Left;
        throw new ArgumentException("Value not found on domino");
    }

    public override string ToString()
    {
        return $"[{Left}|{Right}]";
    }

    public override bool Equals(object? obj)
    {
        if (obj is not Domino other) return false;
        return (Left == other.Left && Right == other.Right) ||
               (Left == other.Right && Right == other.Left);
    }

    public override int GetHashCode()
    {
        // Ensure same hash for equivalent dominoes regardless of order
        return Math.Min(Left, Right) * 7 + Math.Max(Left, Right);
    }
}