use crate::game::domino::{Domino, DominoPlay, PlayPosition};
use crate::game::state::GameState;

/// Validate if a move is legal according to TuDomino rules
pub fn is_valid_move(game_state: &GameState, player_id: usize, play: &DominoPlay) -> bool {
    // Check if it's the player's turn
    if player_id != game_state.current_player {
        return false;
    }

    // Check if player is out
    if game_state.players[player_id].is_out {
        return false;
    }

    // Check if player has this domino
    if !game_state.players[player_id].has_domino(&play.domino) {
        return false;
    }

    // Special case: first move must be double-6
    if game_state.chain.is_empty() {
        return play.domino == Domino::new(6, 6);
    }

    // Get the domino as it would appear after the play
    let played_domino = play.played_domino();

    // Check if the connection is valid
    match play.position {
        PlayPosition::Left => {
            if let Some(left_value) = game_state.chain.left_end() {
                played_domino.right == left_value
            } else {
                false // Chain should not be empty at this point
            }
        }
        PlayPosition::Right => {
            if let Some(right_value) = game_state.chain.right_end() {
                played_domino.left == right_value
            } else {
                false // Chain should not be empty at this point
            }
        }
    }
}

/// Check if a player can make any valid moves
#[allow(dead_code)]
pub fn can_player_move(game_state: &GameState, player_id: usize) -> bool {
    !game_state.get_valid_moves(player_id).is_empty()
}

/// Check if passing is a legal action for a player
/// According to TuDomino rules, passing when you have valid moves results in auto-loss
#[allow(dead_code)]
pub fn can_player_pass(game_state: &GameState, player_id: usize) -> bool {
    // Can only pass if you have no valid moves
    !can_player_move(game_state, player_id)
}

/// Validate a domino play without executing it
#[allow(dead_code)]
pub fn validate_play(game_state: &GameState, player_id: usize, play: &DominoPlay) -> Result<(), String> {
    if player_id != game_state.current_player {
        return Err("It's not your turn".to_string());
    }

    if game_state.players[player_id].is_out {
        return Err("You are out of this game".to_string());
    }

    if !game_state.players[player_id].has_domino(&play.domino) {
        return Err("You don't have this domino".to_string());
    }

    if game_state.chain.is_empty() {
        if play.domino != Domino::new(6, 6) {
            return Err("First move must be double-6".to_string());
        }
        return Ok(());
    }

    let played_domino = play.played_domino();

    match play.position {
        PlayPosition::Left => {
            if let Some(left_value) = game_state.chain.left_end() {
                if played_domino.right != left_value {
                    return Err(format!(
                        "Domino {} doesn't connect to left end ({})",
                        format_domino(played_domino),
                        left_value
                    ));
                }
            } else {
                return Err("Cannot play on left end of empty chain".to_string());
            }
        }
        PlayPosition::Right => {
            if let Some(right_value) = game_state.chain.right_end() {
                if played_domino.left != right_value {
                    return Err(format!(
                        "Domino {} doesn't connect to right end ({})",
                        format_domino(played_domino),
                        right_value
                    ));
                }
            } else {
                return Err("Cannot play on right end of empty chain".to_string());
            }
        }
    }

    Ok(())
}

/// Format a domino for display
fn format_domino(domino: Domino) -> String {
    format!("{}|{}", domino.left, domino.right)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::game::state::{GameState, PlayerType, Team};

    #[test]
    fn test_first_move_validation() {
        let mut game_state = GameState::new();
        game_state.start_new_game();

        // Ensure we have the double-6
        let double_six = Domino::new(6, 6);
        if !game_state.players[0].has_domino(&double_six) {
            game_state.players[0].hand.push(double_six);
        }
        game_state.current_player = 0;

        let valid_play = DominoPlay::new(double_six, PlayPosition::Left, false);
        assert!(is_valid_move(&game_state, 0, &valid_play));

        let invalid_play = DominoPlay::new(Domino::new(3, 4), PlayPosition::Left, false);
        assert!(!is_valid_move(&game_state, 0, &invalid_play));
    }

    #[test]
    fn test_connection_validation() {
        let mut game_state = GameState::new();

        // Set up a simple chain
        game_state.chain.dominoes.push(Domino::new(6, 3));

        // Player should be able to connect 3|5 to the right end
        let domino = Domino::new(3, 5);
        game_state.players[0].hand.push(domino);
        game_state.current_player = 0;

        let valid_play = DominoPlay::new(domino, PlayPosition::Right, false);
        assert!(is_valid_move(&game_state, 0, &valid_play));

        // Should not be able to connect to the wrong end
        let invalid_play = DominoPlay::new(domino, PlayPosition::Left, false);
        assert!(!is_valid_move(&game_state, 0, &invalid_play));
    }
}