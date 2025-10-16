use bevy::prelude::*;
use serde::{Deserialize, Serialize};
use rand::seq::SliceRandom;
use rand::thread_rng;

use crate::game::domino::{Domino, DominoPlay, PlayPosition, create_domino_set};
use crate::game::rules;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum PlayerType {
    Human,
    Bot,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum Team {
    A, // Human + Bot2 (opposite positions)
    B, // Bot1 + Bot3 (opposite positions)
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Player {
    pub id: usize,
    pub player_type: PlayerType,
    pub team: Team,
    pub hand: Vec<Domino>,
    pub is_out: bool, // True if player passed (out for the game)
}

impl Player {
    pub fn new(id: usize, player_type: PlayerType, team: Team) -> Self {
        Self {
            id,
            player_type,
            team,
            hand: Vec::new(),
            is_out: false,
        }
    }

    pub fn has_domino(&self, domino: &Domino) -> bool {
        self.hand.contains(domino)
    }

    pub fn remove_domino(&mut self, domino: &Domino) -> bool {
        if let Some(pos) = self.hand.iter().position(|d| d == domino) {
            self.hand.remove(pos);
            true
        } else {
            false
        }
    }

    pub fn pip_count(&self) -> u8 {
        self.hand.iter().map(|d| d.pip_count()).sum()
    }

    pub fn has_double_six(&self) -> bool {
        self.hand.contains(&Domino::new(6, 6))
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DominoChain {
    pub dominoes: Vec<Domino>,
}

impl DominoChain {
    pub fn new() -> Self {
        Self {
            dominoes: Vec::new(),
        }
    }

    pub fn is_empty(&self) -> bool {
        self.dominoes.is_empty()
    }

    pub fn left_end(&self) -> Option<u8> {
        self.dominoes.first().map(|d| d.left)
    }

    pub fn right_end(&self) -> Option<u8> {
        self.dominoes.last().map(|d| d.right)
    }

    #[allow(dead_code)]
    pub fn can_play_left(&self, domino: &Domino) -> bool {
        if let Some(left_value) = self.left_end() {
            domino.can_connect_to(left_value)
        } else {
            true // First domino can be played anywhere
        }
    }

    #[allow(dead_code)]
    pub fn can_play_right(&self, domino: &Domino) -> bool {
        if let Some(right_value) = self.right_end() {
            domino.can_connect_to(right_value)
        } else {
            true // First domino can be played anywhere
        }
    }

    pub fn play_domino(&mut self, play: &DominoPlay) -> Result<(), String> {
        let domino = play.played_domino();

        match play.position {
            PlayPosition::Left => {
                if let Some(left_value) = self.left_end() {
                    if domino.right != left_value {
                        return Err("Domino doesn't connect to left end".to_string());
                    }
                }
                self.dominoes.insert(0, domino);
            }
            PlayPosition::Right => {
                if let Some(right_value) = self.right_end() {
                    if domino.left != right_value {
                        return Err("Domino doesn't connect to right end".to_string());
                    }
                }
                self.dominoes.push(domino);
            }
        }

        Ok(())
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum GamePhase {
    Setup,
    Playing,
    GameOver,
    MatchOver,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Score {
    pub team_a: u8,
    pub team_b: u8,
}

impl Score {
    pub fn new() -> Self {
        Self {
            team_a: 0,
            team_b: 0,
        }
    }

    pub fn add_points(&mut self, team: Team, points: u8) {
        match team {
            Team::A => self.team_a += points,
            Team::B => self.team_b += points,
        }
    }

    pub fn winner(&self) -> Option<Team> {
        if self.team_a >= 6 {
            Some(Team::A)
        } else if self.team_b >= 6 {
            Some(Team::B)
        } else {
            None
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GameState {
    pub players: Vec<Player>,
    pub chain: DominoChain,
    pub current_player: usize,
    pub phase: GamePhase,
    pub score: Score,
    pub game_log: Vec<String>,
    pub next_game_points: u8, // Usually 1, but 2 if previous game was tied between opposing teams
}

impl Default for GameState {
    fn default() -> Self {
        Self::new()
    }
}

impl Resource for GameState {}

impl GameState {
    pub fn new() -> Self {
        let mut players = Vec::new();

        // Player 0: Human (bottom), Team A
        players.push(Player::new(0, PlayerType::Human, Team::A));

        // Player 1: Bot (left), Team B
        players.push(Player::new(1, PlayerType::Bot, Team::B));

        // Player 2: Bot (top), Team A (partner with human)
        players.push(Player::new(2, PlayerType::Bot, Team::A));

        // Player 3: Bot (right), Team B
        players.push(Player::new(3, PlayerType::Bot, Team::B));

        Self {
            players,
            chain: DominoChain::new(),
            current_player: 0,
            phase: GamePhase::Setup,
            score: Score::new(),
            game_log: Vec::new(),
            next_game_points: 1,
        }
    }

    pub fn start_new_game(&mut self) {
        // Reset players
        for player in &mut self.players {
            player.hand.clear();
            player.is_out = false;
        }

        // Create and shuffle domino set
        let mut dominoes = create_domino_set();
        dominoes.shuffle(&mut thread_rng());

        // Deal 7 dominoes to each player
        for i in 0..4 {
            for _ in 0..7 {
                if let Some(domino) = dominoes.pop() {
                    self.players[i].hand.push(domino);
                }
            }
        }

        // Reset chain
        self.chain = DominoChain::new();

        // Find player with double-6
        let starting_player = self.players
            .iter()
            .position(|p| p.has_double_six())
            .unwrap_or(0); // Fallback to player 0 if no double-6 (shouldn't happen)

        self.current_player = starting_player;
        self.phase = GamePhase::Playing;

        // Log game start
        self.game_log.push(format!("New game started. Player {} must play double-6.", starting_player));
    }

    pub fn get_valid_moves(&self, player_id: usize) -> Vec<DominoPlay> {
        if player_id >= self.players.len() || self.players[player_id].is_out {
            return Vec::new();
        }

        let player = &self.players[player_id];
        let mut valid_moves = Vec::new();

        for domino in &player.hand {
            // Special case: first move must be double-6
            if self.chain.is_empty() {
                if *domino == Domino::new(6, 6) {
                    valid_moves.push(DominoPlay::new(*domino, PlayPosition::Left, false));
                }
                continue;
            }

            // Check if can play on left end
            if let Some(left_value) = self.chain.left_end() {
                if domino.left == left_value {
                    valid_moves.push(DominoPlay::new(*domino, PlayPosition::Left, false));
                } else if domino.right == left_value {
                    valid_moves.push(DominoPlay::new(*domino, PlayPosition::Left, true));
                }
            }

            // Check if can play on right end
            if let Some(right_value) = self.chain.right_end() {
                if domino.left == right_value {
                    valid_moves.push(DominoPlay::new(*domino, PlayPosition::Right, false));
                } else if domino.right == right_value {
                    valid_moves.push(DominoPlay::new(*domino, PlayPosition::Right, true));
                }
            }
        }

        valid_moves
    }

    pub fn make_move(&mut self, player_id: usize, play: DominoPlay) -> Result<(), String> {
        // Validate the move
        if !rules::is_valid_move(self, player_id, &play) {
            return Err("Invalid move".to_string());
        }

        // Remove domino from player's hand
        let player = &mut self.players[player_id];
        if !player.remove_domino(&play.domino) {
            return Err("Player doesn't have this domino".to_string());
        }

        // Play the domino on the chain
        self.chain.play_domino(&play)?;

        // Log the move
        let domino_str = if play.flipped {
            format!("{}|{} (flipped)", play.domino.right, play.domino.left)
        } else {
            format!("{}|{}", play.domino.left, play.domino.right)
        };

        let position_str = match play.position {
            PlayPosition::Left => "left",
            PlayPosition::Right => "right",
        };

        self.game_log.push(format!(
            "Player {} played {} on {} end",
            player_id, domino_str, position_str
        ));

        // Check win condition
        if self.players[player_id].hand.is_empty() {
            self.handle_game_end(Some(self.players[player_id].team));
        } else if self.is_game_blocked() {
            self.handle_blocked_game();
        } else {
            // Move to next player
            self.advance_turn();
        }

        Ok(())
    }

    pub fn pass_turn(&mut self, player_id: usize) -> Result<(), String> {
        if player_id != self.current_player {
            return Err("Not your turn".to_string());
        }

        if !self.get_valid_moves(player_id).is_empty() {
            return Err("Cannot pass when you have valid moves - this results in auto-loss!".to_string());
        }

        // Mark player as out
        self.players[player_id].is_out = true;
        self.game_log.push(format!("Player {} passed and is out of the game.", player_id));

        // Check if game should end
        if self.count_active_players() <= 1 {
            self.handle_blocked_game();
        } else {
            self.advance_turn();
        }

        Ok(())
    }

    fn advance_turn(&mut self) {
        loop {
            self.current_player = (self.current_player + 1) % 4;
            if !self.players[self.current_player].is_out {
                break;
            }
        }
    }

    fn count_active_players(&self) -> usize {
        self.players.iter().filter(|p| !p.is_out).count()
    }

    fn is_game_blocked(&self) -> bool {
        // Game is blocked if no active player has valid moves
        for i in 0..4 {
            if !self.players[i].is_out && !self.get_valid_moves(i).is_empty() {
                return false;
            }
        }
        true
    }

    fn handle_game_end(&mut self, winning_team: Option<Team>) {
        if let Some(team) = winning_team {
            self.score.add_points(team, self.next_game_points);
            self.game_log.push(format!(
                "Team {:?} wins the game! (+{} point{})",
                team,
                self.next_game_points,
                if self.next_game_points == 1 { "" } else { "s" }
            ));
        }

        // Reset next game points
        self.next_game_points = 1;

        // Check if match is over
        if let Some(match_winner) = self.score.winner() {
            self.phase = GamePhase::MatchOver;
            self.game_log.push(format!("Match over! Team {:?} wins the match!", match_winner));
        } else {
            self.phase = GamePhase::GameOver;
        }
    }

    fn handle_blocked_game(&mut self) {
        // Find the team(s) with the lowest pip count
        let mut team_pips = std::collections::HashMap::new();

        for player in &self.players {
            if !player.is_out {
                let entry = team_pips.entry(player.team).or_insert(0);
                *entry += player.pip_count() as u32;
            }
        }

        self.game_log.push("Game blocked! Counting pips...".to_string());

        if team_pips.is_empty() {
            // All players are out, no winner
            self.game_log.push("All players out, no winner.".to_string());
            self.phase = GamePhase::GameOver;
            return;
        }

        let min_pips = *team_pips.values().min().unwrap();
        let winning_teams: Vec<Team> = team_pips
            .iter()
            .filter(|(_, &pips)| pips == min_pips)
            .map(|(&team, _)| team)
            .collect();

        match winning_teams.len() {
            1 => {
                let winning_team = winning_teams[0];
                self.game_log.push(format!(
                    "Team {:?} has lowest pip count ({}) and wins!",
                    winning_team, min_pips
                ));
                self.handle_game_end(Some(winning_team));
            }
            2 => {
                // Tie between opposing teams - next game is worth 2 points
                self.next_game_points = 2;
                self.game_log.push(format!(
                    "Tie between teams with {} pips each! Next game worth 2 points.",
                    min_pips
                ));
                self.phase = GamePhase::GameOver;
            }
            _ => {
                // This shouldn't happen with 2 teams, but handle gracefully
                self.game_log.push("Unexpected tie situation.".to_string());
                self.phase = GamePhase::GameOver;
            }
        }
    }

    pub fn reset_match(&mut self) {
        *self = Self::new();
    }
}

pub fn setup_game(mut game_state: ResMut<GameState>) {
    game_state.start_new_game();
}

#[derive(Event)]
pub struct GameEvent {
    pub event_type: GameEventType,
}

#[derive(Debug)]
pub enum GameEventType {
    NewGame,
    ResetMatch,
}

pub fn handle_game_events(
    mut game_state: ResMut<GameState>,
    mut events: EventReader<GameEvent>,
) {
    for event in events.read() {
        match event.event_type {
            GameEventType::NewGame => {
                if matches!(game_state.phase, GamePhase::GameOver) {
                    game_state.start_new_game();
                }
            }
            GameEventType::ResetMatch => {
                game_state.reset_match();
            }
        }
    }
}