use bevy::prelude::*;
use bevy::sprite::Anchor;

use crate::game::domino::{Domino, PlayPosition};
use crate::game::state::{GameState, PlayerType, GamePhase, GameEvent, GameEventType};

// Constants for rendering
const DOMINO_WIDTH: f32 = 60.0;
const DOMINO_HEIGHT: f32 = 120.0;
const DOMINO_SPACING: f32 = 70.0;
const PIP_RADIUS: f32 = 4.0;
const BOARD_DOMINO_SCALE: f32 = 0.8;

// Component tags
#[derive(Component)]
pub struct PlayerHandDomino {
    pub domino: Domino,
    #[allow(dead_code)]
    pub player_id: usize,
}

#[derive(Component)]
pub struct BoardDomino;

#[derive(Component)]
pub struct LeftEndMarker;

#[derive(Component)]
pub struct RightEndMarker;

#[derive(Component)]
pub struct ScoreText;

#[derive(Component)]
pub struct GameLogText;

#[derive(Component)]
pub struct CurrentPlayerIndicator;

#[derive(Component)]
pub struct NewGameButton;

#[derive(Component)]
pub struct ResetMatchButton;

// Resource to track selected domino for human player
#[derive(Resource, Default)]
pub struct SelectedDomino {
    pub domino: Option<Domino>,
}

pub fn setup_ui(mut commands: Commands) {
    // Setup camera
    commands.spawn(Camera2dBundle::default());

    // Initialize selected domino resource
    commands.insert_resource(SelectedDomino::default());

    // Setup UI root
    commands.spawn(NodeBundle {
        style: Style {
            width: Val::Percent(100.0),
            height: Val::Percent(100.0),
            flex_direction: FlexDirection::Column,
            ..default()
        },
        ..default()
    }).with_children(|parent| {
        // Top bar with scores and controls
        parent.spawn(NodeBundle {
            style: Style {
                width: Val::Percent(100.0),
                height: Val::Px(80.0),
                justify_content: JustifyContent::SpaceBetween,
                align_items: AlignItems::Center,
                padding: UiRect::all(Val::Px(10.0)),
                ..default()
            },
            background_color: Color::srgb(0.1, 0.1, 0.1).into(),
            ..default()
        }).with_children(|parent| {
            // Score display
            parent.spawn((
                TextBundle::from_section(
                    "Score: Team A: 0 - Team B: 0",
                    TextStyle {
                        font_size: 24.0,
                        color: Color::WHITE,
                        ..default()
                    },
                ),
                ScoreText,
            ));

            // Current player indicator
            parent.spawn((
                TextBundle::from_section(
                    "Current Player: Human",
                    TextStyle {
                        font_size: 20.0,
                        color: Color::srgb(1.0, 1.0, 0.0),
                        ..default()
                    },
                ),
                CurrentPlayerIndicator,
            ));

            // Control buttons
            parent.spawn(NodeBundle {
                style: Style {
                    flex_direction: FlexDirection::Row,
                    column_gap: Val::Px(10.0),
                    ..default()
                },
                ..default()
            }).with_children(|parent| {
                // New Game button
                parent.spawn((
                    ButtonBundle {
                        style: Style {
                            width: Val::Px(120.0),
                            height: Val::Px(40.0),
                            justify_content: JustifyContent::Center,
                            align_items: AlignItems::Center,
                            ..default()
                        },
                        background_color: Color::srgb(0.2, 0.7, 0.2).into(),
                        ..default()
                    },
                    NewGameButton,
                )).with_children(|parent| {
                    parent.spawn(TextBundle::from_section(
                        "New Game",
                        TextStyle {
                            font_size: 16.0,
                            color: Color::WHITE,
                            ..default()
                        },
                    ));
                });

                // Reset Match button
                parent.spawn((
                    ButtonBundle {
                        style: Style {
                            width: Val::Px(120.0),
                            height: Val::Px(40.0),
                            justify_content: JustifyContent::Center,
                            align_items: AlignItems::Center,
                            ..default()
                        },
                        background_color: Color::srgb(0.7, 0.2, 0.2).into(),
                        ..default()
                    },
                    ResetMatchButton,
                )).with_children(|parent| {
                    parent.spawn(TextBundle::from_section(
                        "Reset Match",
                        TextStyle {
                            font_size: 16.0,
                            color: Color::WHITE,
                            ..default()
                        },
                    ));
                });
            });
        });

        // Game area container
        parent.spawn(NodeBundle {
            style: Style {
                width: Val::Percent(100.0),
                flex_grow: 1.0,
                flex_direction: FlexDirection::Row,
                ..default()
            },
            ..default()
        }).with_children(|parent| {
            // Left sidebar - game log
            parent.spawn(NodeBundle {
                style: Style {
                    width: Val::Px(300.0),
                    height: Val::Percent(100.0),
                    padding: UiRect::all(Val::Px(10.0)),
                    ..default()
                },
                background_color: Color::srgb(0.05, 0.05, 0.05).into(),
                ..default()
            }).with_children(|parent| {
                parent.spawn((
                    TextBundle::from_section(
                        "Game Log:\n",
                        TextStyle {
                            font_size: 14.0,
                            color: Color::WHITE,
                            ..default()
                        },
                    ),
                    GameLogText,
                ));
            });

            // Main game area
            parent.spawn(NodeBundle {
                style: Style {
                    flex_grow: 1.0,
                    height: Val::Percent(100.0),
                    ..default()
                },
                background_color: Color::srgb(0.0, 0.3, 0.0).into(), // Green felt
                ..default()
            });
        });
    });
}

pub fn update_game_display(
    game_state: Res<GameState>,
    mut commands: Commands,
    mut score_query: Query<&mut Text, (With<ScoreText>, Without<CurrentPlayerIndicator>)>,
    mut indicator_query: Query<&mut Text, (With<CurrentPlayerIndicator>, Without<ScoreText>)>,
    hand_dominoes: Query<Entity, With<PlayerHandDomino>>,
    board_dominoes: Query<Entity, With<BoardDomino>>,
    selected_domino: Res<SelectedDomino>,
) {
    if !game_state.is_changed() {
        return;
    }

    // Update score display
    if let Ok(mut score_text) = score_query.get_single_mut() {
        score_text.sections[0].value = format!(
            "Score: Team A: {} - Team B: {}",
            game_state.score.team_a, game_state.score.team_b
        );
    }

    // Update current player indicator
    if let Ok(mut indicator_text) = indicator_query.get_single_mut() {
        let current_player = &game_state.players[game_state.current_player];
        let player_name = match current_player.player_type {
            PlayerType::Human => "Human".to_string(),
            PlayerType::Bot => format!("Bot {}", current_player.id),
        };

        let status = match game_state.phase {
            GamePhase::Playing => {
                if current_player.is_out {
                    format!("{} (OUT)", player_name)
                } else {
                    player_name
                }
            }
            GamePhase::GameOver => "Game Over".to_string(),
            GamePhase::MatchOver => "Match Over".to_string(),
            GamePhase::Setup => "Setting up...".to_string(),
        };

        indicator_text.sections[0].value = format!("Current Player: {}", status);
    }

    // Clear existing dominoes
    for entity in hand_dominoes.iter() {
        commands.entity(entity).despawn_recursive();
    }
    for entity in board_dominoes.iter() {
        commands.entity(entity).despawn_recursive();
    }

    // Render human hand at bottom
    let human_player = &game_state.players[0];
    let hand_start_x = -(human_player.hand.len() as f32 * DOMINO_SPACING) / 2.0;

    for (i, domino) in human_player.hand.iter().enumerate() {
        let x = hand_start_x + i as f32 * DOMINO_SPACING;
        let y = -300.0; // Bottom of screen

        let mut color = Color::WHITE;
        if let Some(selected) = selected_domino.domino {
            if *domino == selected {
                color = Color::srgb(1.0, 1.0, 0.0); // Highlight selected domino
            }
        }

        spawn_domino_sprite(&mut commands, *domino, Vec3::new(x, y, 1.0), color, Some(PlayerHandDomino {
            domino: *domino,
            player_id: 0,
        }));
    }

    // Render board chain
    render_domino_chain(&mut commands, &game_state.chain.dominoes);

    // Render other players' domino counts
    render_player_info(&mut commands, &game_state);
}

fn spawn_domino_sprite(
    commands: &mut Commands,
    domino: Domino,
    position: Vec3,
    color: Color,
    marker: Option<PlayerHandDomino>,
) {
    let mut entity_commands = commands.spawn((
        SpriteBundle {
            sprite: Sprite {
                color,
                custom_size: Some(Vec2::new(DOMINO_WIDTH, DOMINO_HEIGHT)),
                anchor: Anchor::Center,
                ..default()
            },
            transform: Transform::from_translation(position),
            ..default()
        },
    ));

    if let Some(marker) = marker {
        entity_commands.insert(marker);
    }

    let entity = entity_commands.id();

    // Add pips as child entities
    commands.entity(entity).with_children(|parent| {
        // Top half pips (left value)
        add_pips(parent, domino.left, Vec3::new(0.0, DOMINO_HEIGHT / 4.0, 0.1));

        // Bottom half pips (right value)
        add_pips(parent, domino.right, Vec3::new(0.0, -DOMINO_HEIGHT / 4.0, 0.1));

        // Center line
        parent.spawn(SpriteBundle {
            sprite: Sprite {
                color: Color::BLACK,
                custom_size: Some(Vec2::new(DOMINO_WIDTH * 0.8, 2.0)),
                ..default()
            },
            transform: Transform::from_translation(Vec3::new(0.0, 0.0, 0.1)),
            ..default()
        });
    });
}

fn add_pips(parent: &mut ChildBuilder, value: u8, offset: Vec3) {
    let pip_positions = get_pip_positions(value);

    for pos in pip_positions {
        parent.spawn(SpriteBundle {
            sprite: Sprite {
                color: Color::BLACK,
                custom_size: Some(Vec2::new(PIP_RADIUS * 2.0, PIP_RADIUS * 2.0)),
                ..default()
            },
            transform: Transform::from_translation(Vec3::new(
                pos.x * DOMINO_WIDTH * 0.3,
                pos.y * DOMINO_HEIGHT * 0.15,
                0.2,
            ) + offset),
            ..default()
        });
    }
}

fn get_pip_positions(value: u8) -> Vec<Vec2> {
    match value {
        0 => vec![],
        1 => vec![Vec2::ZERO],
        2 => vec![Vec2::new(-1.0, 1.0), Vec2::new(1.0, -1.0)],
        3 => vec![Vec2::new(-1.0, 1.0), Vec2::ZERO, Vec2::new(1.0, -1.0)],
        4 => vec![
            Vec2::new(-1.0, 1.0), Vec2::new(1.0, 1.0),
            Vec2::new(-1.0, -1.0), Vec2::new(1.0, -1.0),
        ],
        5 => vec![
            Vec2::new(-1.0, 1.0), Vec2::new(1.0, 1.0),
            Vec2::ZERO,
            Vec2::new(-1.0, -1.0), Vec2::new(1.0, -1.0),
        ],
        6 => vec![
            Vec2::new(-1.0, 1.0), Vec2::new(1.0, 1.0),
            Vec2::new(-1.0, 0.0), Vec2::new(1.0, 0.0),
            Vec2::new(-1.0, -1.0), Vec2::new(1.0, -1.0),
        ],
        _ => vec![],
    }
}

fn render_domino_chain(commands: &mut Commands, dominoes: &[Domino]) {
    if dominoes.is_empty() {
        return;
    }

    let chain_start_x = -(dominoes.len() as f32 * DOMINO_WIDTH * BOARD_DOMINO_SCALE * 1.1) / 2.0;

    for (i, domino) in dominoes.iter().enumerate() {
        let x = chain_start_x + i as f32 * DOMINO_WIDTH * BOARD_DOMINO_SCALE * 1.1;
        let y = 0.0;

        let mut entity_commands = commands.spawn((
            SpriteBundle {
                sprite: Sprite {
                    color: Color::WHITE,
                    custom_size: Some(Vec2::new(
                        DOMINO_WIDTH * BOARD_DOMINO_SCALE,
                        DOMINO_HEIGHT * BOARD_DOMINO_SCALE,
                    )),
                    anchor: Anchor::Center,
                    ..default()
                },
                transform: Transform::from_translation(Vec3::new(x, y, 0.5)),
                ..default()
            },
            BoardDomino,
        ));

        // Add markers for ends
        if i == 0 {
            entity_commands.insert(LeftEndMarker);
        }
        if i == dominoes.len() - 1 {
            entity_commands.insert(RightEndMarker);
        }

        let entity = entity_commands.id();

        // Add pips as child entities
        commands.entity(entity).with_children(|parent| {
            // Top half pips (left value)
            add_pips_scaled(parent, domino.left, Vec3::new(0.0, DOMINO_HEIGHT * BOARD_DOMINO_SCALE / 4.0, 0.1), BOARD_DOMINO_SCALE);

            // Bottom half pips (right value)
            add_pips_scaled(parent, domino.right, Vec3::new(0.0, -DOMINO_HEIGHT * BOARD_DOMINO_SCALE / 4.0, 0.1), BOARD_DOMINO_SCALE);

            // Center line
            parent.spawn(SpriteBundle {
                sprite: Sprite {
                    color: Color::BLACK,
                    custom_size: Some(Vec2::new(DOMINO_WIDTH * BOARD_DOMINO_SCALE * 0.8, 2.0)),
                    ..default()
                },
                transform: Transform::from_translation(Vec3::new(0.0, 0.0, 0.1)),
                ..default()
            });
        });
    }
}

fn add_pips_scaled(parent: &mut ChildBuilder, value: u8, offset: Vec3, scale: f32) {
    let pip_positions = get_pip_positions(value);

    for pos in pip_positions {
        parent.spawn(SpriteBundle {
            sprite: Sprite {
                color: Color::BLACK,
                custom_size: Some(Vec2::new(PIP_RADIUS * 2.0 * scale, PIP_RADIUS * 2.0 * scale)),
                ..default()
            },
            transform: Transform::from_translation(Vec3::new(
                pos.x * DOMINO_WIDTH * 0.3 * scale,
                pos.y * DOMINO_HEIGHT * 0.15 * scale,
                0.2,
            ) + offset),
            ..default()
        });
    }
}

fn render_player_info(commands: &mut Commands, game_state: &GameState) {
    let positions = [
        Vec3::new(0.0, -350.0, 2.0),    // Human (bottom)
        Vec3::new(-500.0, 0.0, 2.0),   // Bot 1 (left)
        Vec3::new(0.0, 300.0, 2.0),    // Bot 2 (top)
        Vec3::new(500.0, 0.0, 2.0),    // Bot 3 (right)
    ];

    for (i, player) in game_state.players.iter().enumerate() {
        let position = positions[i];
        let player_name = match player.player_type {
            PlayerType::Human => "Human".to_string(),
            PlayerType::Bot => format!("Bot {}", i),
        };

        let mut text_color = Color::WHITE;
        if i == game_state.current_player && !player.is_out {
            text_color = Color::srgb(1.0, 1.0, 0.0);
        }
        if player.is_out {
            text_color = Color::srgb(1.0, 0.0, 0.0);
        }

        let status = if player.is_out { " (OUT)" } else { "" };

        commands.spawn(Text2dBundle {
            text: Text::from_section(
                format!("{}: {}{}", player_name, player.hand.len(), status),
                TextStyle {
                    font_size: 20.0,
                    color: text_color,
                    ..default()
                },
            ),
            transform: Transform::from_translation(position),
            ..default()
        });
    }
}

pub fn handle_domino_clicks(
    mut selected_domino: ResMut<SelectedDomino>,
    game_state: Res<GameState>,
    mouse_input: Res<ButtonInput<MouseButton>>,
    window_query: Query<&Window>,
    camera_query: Query<(&Camera, &GlobalTransform)>,
    domino_query: Query<(&Transform, &PlayerHandDomino)>,
) {
    if !mouse_input.just_pressed(MouseButton::Left) {
        return;
    }

    // Only handle clicks during human turn
    if game_state.current_player != 0 || game_state.players[0].is_out {
        return;
    }

    let Ok(window) = window_query.get_single() else { return; };
    let Ok((camera, camera_transform)) = camera_query.get_single() else { return; };

    let Some(cursor_position) = window.cursor_position() else { return; };

    // Convert screen position to world position
    let Some(world_position) = camera.viewport_to_world_2d(camera_transform, cursor_position) else { return; };

    // Check if click is on a domino
    for (transform, hand_domino) in domino_query.iter() {
        let domino_position = transform.translation.truncate();
        let distance = world_position.distance(domino_position);

        if distance <= DOMINO_WIDTH / 2.0 {
            selected_domino.domino = Some(hand_domino.domino);
            break;
        }
    }
}

pub fn handle_board_clicks(
    mut game_state: ResMut<GameState>,
    mut selected_domino: ResMut<SelectedDomino>,
    mouse_input: Res<ButtonInput<MouseButton>>,
    window_query: Query<&Window>,
    camera_query: Query<(&Camera, &GlobalTransform)>,
    left_end_query: Query<&Transform, (With<LeftEndMarker>, Without<RightEndMarker>)>,
    right_end_query: Query<&Transform, (With<RightEndMarker>, Without<LeftEndMarker>)>,
) {
    if !mouse_input.just_pressed(MouseButton::Left) {
        return;
    }

    // Only handle clicks during human turn with a selected domino
    if game_state.current_player != 0 || game_state.players[0].is_out {
        return;
    }

    let Some(selected) = selected_domino.domino else { return; };

    let Ok(window) = window_query.get_single() else { return; };
    let Ok((camera, camera_transform)) = camera_query.get_single() else { return; };

    let Some(cursor_position) = window.cursor_position() else { return; };
    let Some(world_position) = camera.viewport_to_world_2d(camera_transform, cursor_position) else { return; };

    // Determine which end to play on based on click position
    let mut play_position = None;

    if game_state.chain.is_empty() {
        // First domino - can play anywhere in the center
        if world_position.distance(Vec2::ZERO) <= 100.0 {
            play_position = Some(PlayPosition::Left);
        }
    } else {
        // Check left end
        if let Ok(left_transform) = left_end_query.get_single() {
            let left_pos = left_transform.translation.truncate();
            if world_position.distance(left_pos) <= DOMINO_WIDTH {
                play_position = Some(PlayPosition::Left);
            }
        }

        // Check right end
        if let Ok(right_transform) = right_end_query.get_single() {
            let right_pos = right_transform.translation.truncate();
            if world_position.distance(right_pos) <= DOMINO_WIDTH {
                play_position = Some(PlayPosition::Right);
            }
        }
    }

    if let Some(position) = play_position {
        // Determine if domino needs to be flipped
        let valid_moves = game_state.get_valid_moves(0);

        for mov in valid_moves {
            if mov.domino == selected && mov.position == position {
                // Attempt to make the move
                if game_state.make_move(0, mov).is_ok() {
                    selected_domino.domino = None; // Clear selection
                }
                break;
            }
        }
    }
}

pub fn update_game_log(
    game_state: Res<GameState>,
    mut log_query: Query<&mut Text, With<GameLogText>>,
) {
    if !game_state.is_changed() {
        return;
    }

    if let Ok(mut log_text) = log_query.get_single_mut() {
        let mut log_content = "Game Log:\n".to_string();

        // Show last 15 log entries
        let start_index = game_state.game_log.len().saturating_sub(15);
        for entry in &game_state.game_log[start_index..] {
            log_content.push_str(&format!("{}\n", entry));
        }

        log_text.sections[0].value = log_content;
    }
}

pub fn handle_button_clicks(
    mut interaction_query: Query<
        (&Interaction, &mut BackgroundColor),
        (Changed<Interaction>, With<Button>),
    >,
    new_game_query: Query<&Interaction, (With<NewGameButton>, Without<ResetMatchButton>)>,
    reset_match_query: Query<&Interaction, (With<ResetMatchButton>, Without<NewGameButton>)>,
    mut game_events: EventWriter<GameEvent>,
) {
    for (interaction, mut color) in &mut interaction_query {
        match *interaction {
            Interaction::Pressed => {
                *color = Color::srgb(0.35, 0.75, 0.35).into();
            }
            Interaction::Hovered => {
                *color = Color::srgb(0.25, 0.65, 0.25).into();
            }
            Interaction::None => {
                *color = Color::srgb(0.15, 0.55, 0.15).into();
            }
        }
    }

    // Handle new game button
    if let Ok(interaction) = new_game_query.get_single() {
        if *interaction == Interaction::Pressed {
            game_events.send(GameEvent {
                event_type: GameEventType::NewGame,
            });
        }
    }

    // Handle reset match button
    if let Ok(interaction) = reset_match_query.get_single() {
        if *interaction == Interaction::Pressed {
            game_events.send(GameEvent {
                event_type: GameEventType::ResetMatch,
            });
        }
    }
}