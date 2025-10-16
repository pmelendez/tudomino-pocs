use bevy::prelude::*;
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize, Component)]
pub struct Domino {
    pub left: u8,
    pub right: u8,
}

impl Domino {
    pub fn new(left: u8, right: u8) -> Self {
        Self { left, right }
    }

    /// Get pip count (total dots)
    pub fn pip_count(&self) -> u8 {
        self.left + self.right
    }

    /// Check if this is a double (same value on both sides)
    pub fn is_double(&self) -> bool {
        self.left == self.right
    }

    /// Flip the domino (swap left and right)
    pub fn flipped(&self) -> Self {
        Self {
            left: self.right,
            right: self.left,
        }
    }

    /// Check if this domino can connect to a given value
    #[allow(dead_code)]
    pub fn can_connect_to(&self, value: u8) -> bool {
        self.left == value || self.right == value
    }

    /// Get the other side value when connecting to a specific value
    #[allow(dead_code)]
    pub fn other_side(&self, connecting_value: u8) -> Option<u8> {
        if self.left == connecting_value {
            Some(self.right)
        } else if self.right == connecting_value {
            Some(self.left)
        } else {
            None
        }
    }
}

/// Create a standard domino set (0-0 to 6-6, 28 tiles total)
pub fn create_domino_set() -> Vec<Domino> {
    let mut dominoes = Vec::new();

    for left in 0..=6 {
        for right in left..=6 {
            dominoes.push(Domino::new(left, right));
        }
    }

    dominoes
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum PlayPosition {
    Left,  // Connect to the left end of the chain
    Right, // Connect to the right end of the chain
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DominoPlay {
    pub domino: Domino,
    pub position: PlayPosition,
    /// If true, the domino is flipped to make the connection
    pub flipped: bool,
}

impl DominoPlay {
    pub fn new(domino: Domino, position: PlayPosition, flipped: bool) -> Self {
        Self {
            domino,
            position,
            flipped,
        }
    }

    /// Get the domino as it would appear on the board after this play
    pub fn played_domino(&self) -> Domino {
        if self.flipped {
            self.domino.flipped()
        } else {
            self.domino
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_domino_creation() {
        let domino = Domino::new(3, 5);
        assert_eq!(domino.left, 3);
        assert_eq!(domino.right, 5);
        assert_eq!(domino.pip_count(), 8);
        assert!(!domino.is_double());
    }

    #[test]
    fn test_double_domino() {
        let domino = Domino::new(4, 4);
        assert!(domino.is_double());
        assert_eq!(domino.pip_count(), 8);
    }

    #[test]
    fn test_domino_flip() {
        let domino = Domino::new(2, 5);
        let flipped = domino.flipped();
        assert_eq!(flipped.left, 5);
        assert_eq!(flipped.right, 2);
    }

    #[test]
    fn test_can_connect() {
        let domino = Domino::new(2, 5);
        assert!(domino.can_connect_to(2));
        assert!(domino.can_connect_to(5));
        assert!(!domino.can_connect_to(3));
    }

    #[test]
    fn test_other_side() {
        let domino = Domino::new(2, 5);
        assert_eq!(domino.other_side(2), Some(5));
        assert_eq!(domino.other_side(5), Some(2));
        assert_eq!(domino.other_side(3), None);
    }

    #[test]
    fn test_domino_set_size() {
        let set = create_domino_set();
        assert_eq!(set.len(), 28); // 0-0 to 6-6 inclusive
    }
}