pub mod rendering;

use bevy::prelude::*;
use crate::game::bot::BotTimer;

pub struct UiPlugin;

impl Plugin for UiPlugin {
    fn build(&self, app: &mut App) {
        app
            .init_resource::<BotTimer>()
            .add_systems(Startup, rendering::setup_ui)
            .add_systems(Update, (
                rendering::update_game_display,
                rendering::handle_domino_clicks,
                rendering::handle_board_clicks,
                rendering::update_game_log,
                rendering::handle_button_clicks,
            ));
    }
}