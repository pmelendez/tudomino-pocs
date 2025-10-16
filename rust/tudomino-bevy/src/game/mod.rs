pub mod domino;
pub mod state;
pub mod rules;
pub mod bot;

use bevy::prelude::*;

pub struct GamePlugin;

impl Plugin for GamePlugin {
    fn build(&self, app: &mut App) {
        app
            .init_resource::<state::GameState>()
            .add_systems(Startup, state::setup_game)
            .add_systems(Update, (
                state::handle_game_events,
                bot::handle_bot_turns,
            ));
    }
}