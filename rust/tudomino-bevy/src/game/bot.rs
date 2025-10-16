use bevy::prelude::*;
use std::time::Duration;

use crate::game::domino::{DominoPlay};
use crate::game::state::{GameState, PlayerType, GamePhase};

#[derive(Resource)]
pub struct BotTimer {
    timer: Timer,
}

impl Default for BotTimer {
    fn default() -> Self {
        Self {
            timer: Timer::new(Duration::from_secs(1), TimerMode::Once),
        }
    }
}

/// Bot AI that handles automated players
pub struct BotAI;

impl BotAI {
    /// Calculate the best move for a bot player
    pub fn calculate_move(game_state: &GameState, player_id: usize) -> Option<DominoPlay> {
        let valid_moves = game_state.get_valid_moves(player_id);

        if valid_moves.is_empty() {
            return None;
        }

        // Simple AI strategy:
        // 1. Play doubles first (they're harder to get rid of)
        // 2. Among remaining moves, prefer higher pip count dominoes
        // 3. If multiple moves have same pip count, prefer the first one

        let mut best_move = &valid_moves[0];
        let mut best_score = Self::score_move(best_move);

        for mov in &valid_moves[1..] {
            let score = Self::score_move(mov);
            if score > best_score {
                best_move = mov;
                best_score = score;
            }
        }

        Some(best_move.clone())
    }

    /// Score a move for the AI decision making
    /// Higher score = better move
    fn score_move(play: &DominoPlay) -> i32 {
        let domino = play.domino;
        let mut score = domino.pip_count() as i32;

        // Bonus for doubles (they're harder to play later)
        if domino.is_double() {
            score += 20;
        }

        // Small bonus for higher individual values
        score += (domino.left.max(domino.right)) as i32;

        score
    }

    /// Check if a bot should pass (only if no valid moves)
    pub fn should_pass(game_state: &GameState, player_id: usize) -> bool {
        game_state.get_valid_moves(player_id).is_empty()
    }
}

pub fn handle_bot_turns(
    mut game_state: ResMut<GameState>,
    mut bot_timer: ResMut<BotTimer>,
    time: Res<Time>,
) {
    // Only handle bot turns during the playing phase
    if game_state.phase != GamePhase::Playing {
        return;
    }

    let current_player_id = game_state.current_player;
    let current_player = &game_state.players[current_player_id];

    // Only process bot players
    if current_player.player_type != PlayerType::Bot || current_player.is_out {
        return;
    }

    // Update timer
    bot_timer.timer.tick(time.delta());

    // If timer finished, make the bot move
    if bot_timer.timer.finished() {
        // Reset timer for next bot turn
        bot_timer.timer.reset();

        // Calculate bot move
        if let Some(bot_move) = BotAI::calculate_move(&game_state, current_player_id) {
            // Make the move
            if let Err(error) = game_state.make_move(current_player_id, bot_move) {
                // Log error and try to pass instead
                game_state.game_log.push(format!(
                    "Bot {} move failed: {}. Attempting to pass.",
                    current_player_id, error
                ));

                if let Err(pass_error) = game_state.pass_turn(current_player_id) {
                    game_state.game_log.push(format!(
                        "Bot {} cannot pass either: {}. This is a game error.",
                        current_player_id, pass_error
                    ));
                }
            }
        } else if BotAI::should_pass(&game_state, current_player_id) {
            // Bot has no valid moves, must pass
            if let Err(error) = game_state.pass_turn(current_player_id) {
                game_state.game_log.push(format!(
                    "Bot {} cannot pass: {}",
                    current_player_id, error
                ));
            }
        } else {
            // This shouldn't happen - bot has no moves but can't pass
            game_state.game_log.push(format!(
                "Bot {} is in an invalid state: no moves available but cannot pass",
                current_player_id
            ));
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::game::domino::{Domino, PlayPosition};
    use crate::game::state::{Player, Team};

    #[test]
    fn test_bot_ai_prefers_doubles() {
        // Create test dominoes
        let double_domino = Domino::new(4, 4);
        let regular_domino = Domino::new(6, 2); // Higher pip count

        let double_play = DominoPlay::new(double_domino, PlayPosition::Left, false);
        let regular_play = DominoPlay::new(regular_domino, PlayPosition::Left, false);

        let double_score = BotAI::score_move(&double_play);
        let regular_score = BotAI::score_move(&regular_play);

        // Double should score higher despite lower pip count
        assert!(double_score > regular_score);
    }

    #[test]
    fn test_bot_ai_prefers_higher_pips() {
        let low_domino = Domino::new(1, 2);
        let high_domino = Domino::new(5, 6);

        let low_play = DominoPlay::new(low_domino, PlayPosition::Left, false);
        let high_play = DominoPlay::new(high_domino, PlayPosition::Left, false);

        let low_score = BotAI::score_move(&low_play);
        let high_score = BotAI::score_move(&high_play);

        assert!(high_score > low_score);
    }

    #[test]
    fn test_bot_should_pass_with_no_moves() {
        let mut game_state = GameState::new();

        // Create a scenario where bot has no valid moves
        game_state.chain.dominoes.push(Domino::new(6, 6));

        // Give bot only dominoes that can't connect to 6
        let bot_id = 1;
        game_state.players[bot_id].hand = vec![
            Domino::new(1, 2),
            Domino::new(3, 4),
            Domino::new(0, 1),
        ];

        assert!(BotAI::should_pass(&game_state, bot_id));
    }
}