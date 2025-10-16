use std::io::{self, BufRead, BufReader, Write};
use std::sync::{Arc, Mutex};
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};

use crate::game::state::GameState;
use crate::game::domino::{Domino, DominoPlay, PlayPosition};
use crate::game::bot::BotAI;

#[derive(Serialize, Deserialize)]
struct JsonRpcRequest {
    jsonrpc: String,
    method: String,
    params: Option<Value>,
    id: Option<Value>,
}

#[derive(Serialize, Deserialize)]
struct JsonRpcResponse {
    jsonrpc: String,
    result: Option<Value>,
    error: Option<JsonRpcError>,
    id: Option<Value>,
}

#[derive(Serialize, Deserialize)]
struct JsonRpcError {
    code: i32,
    message: String,
    data: Option<Value>,
}

#[derive(Serialize, Deserialize)]
#[allow(dead_code)]
struct McpInitialize {
    #[serde(rename = "protocolVersion")]
    protocol_version: String,
    capabilities: McpCapabilities,
    #[serde(rename = "clientInfo")]
    client_info: McpClientInfo,
}

#[derive(Serialize, Deserialize)]
#[allow(dead_code)]
struct McpCapabilities {
    tools: Option<McpToolsCapability>,
}

#[derive(Serialize, Deserialize)]
struct McpToolsCapability {
    #[serde(rename = "listChanged")]
    list_changed: Option<bool>,
}

#[derive(Serialize, Deserialize)]
#[allow(dead_code)]
struct McpClientInfo {
    name: String,
    version: String,
}

#[derive(Serialize, Deserialize)]
struct McpServerInfo {
    name: String,
    version: String,
}

#[derive(Serialize, Deserialize)]
struct McpInitializeResponse {
    #[serde(rename = "protocolVersion")]
    protocol_version: String,
    capabilities: McpServerCapabilities,
    #[serde(rename = "serverInfo")]
    server_info: McpServerInfo,
}

#[derive(Serialize, Deserialize)]
struct McpServerCapabilities {
    tools: Option<McpToolsCapability>,
}

#[derive(Serialize, Deserialize)]
struct McpTool {
    name: String,
    description: String,
    #[serde(rename = "inputSchema")]
    input_schema: Value,
}

#[derive(Serialize, Deserialize)]
struct McpToolCall {
    name: String,
    arguments: Option<Value>,
}

pub fn run_server() {
    let game_state = Arc::new(Mutex::new(GameState::new()));

    // Initialize the game
    {
        let mut state = game_state.lock().unwrap();
        state.start_new_game();
    }

    let stdin = io::stdin();
    let reader = BufReader::new(stdin);

    for line in reader.lines() {
        match line {
            Ok(input) => {
                if let Some(response) = handle_request(&input, &game_state) {
                    println!("{}", response);
                    io::stdout().flush().unwrap();
                }
            }
            Err(_) => break,
        }
    }
}

fn handle_request(input: &str, game_state: &Arc<Mutex<GameState>>) -> Option<String> {
    let request: JsonRpcRequest = match serde_json::from_str(input) {
        Ok(req) => req,
        Err(_) => return Some(create_error_response(None, -32700, "Parse error".to_string())),
    };

    match request.method.as_str() {
        "initialize" => handle_initialize(&request),
        "tools/list" => handle_tools_list(&request),
        "tools/call" => handle_tool_call(&request, game_state),
        _ => Some(create_error_response(
            request.id,
            -32601,
            "Method not found".to_string(),
        )),
    }
}

fn handle_initialize(request: &JsonRpcRequest) -> Option<String> {
    let response = McpInitializeResponse {
        protocol_version: "2024-11-05".to_string(),
        capabilities: McpServerCapabilities {
            tools: Some(McpToolsCapability {
                list_changed: Some(false),
            }),
        },
        server_info: McpServerInfo {
            name: "TuDomino Server".to_string(),
            version: "1.0.0".to_string(),
        },
    };

    Some(create_success_response(
        request.id.clone(),
        serde_json::to_value(response).unwrap(),
    ))
}

fn handle_tools_list(request: &JsonRpcRequest) -> Option<String> {
    let tools = vec![
        McpTool {
            name: "get_game_state".to_string(),
            description: "Get the current state of the domino game".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {},
                "required": []
            }),
        },
        McpTool {
            name: "make_move".to_string(),
            description: "Execute a move for a player".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {
                    "player_id": {
                        "type": "integer",
                        "description": "The ID of the player making the move (0-3)"
                    },
                    "domino_left": {
                        "type": "integer",
                        "description": "Left value of the domino (0-6)"
                    },
                    "domino_right": {
                        "type": "integer",
                        "description": "Right value of the domino (0-6)"
                    },
                    "position": {
                        "type": "string",
                        "enum": ["left", "right"],
                        "description": "Which end of the chain to play on"
                    },
                    "flipped": {
                        "type": "boolean",
                        "description": "Whether to flip the domino"
                    }
                },
                "required": ["player_id", "domino_left", "domino_right", "position", "flipped"]
            }),
        },
        McpTool {
            name: "get_valid_moves".to_string(),
            description: "Get all valid moves for a player".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {
                    "player_id": {
                        "type": "integer",
                        "description": "The ID of the player (0-3)"
                    }
                },
                "required": ["player_id"]
            }),
        },
        McpTool {
            name: "reset_game".to_string(),
            description: "Start a new game".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {},
                "required": []
            }),
        },
        McpTool {
            name: "simulate_turn".to_string(),
            description: "Let the current bot player make a move automatically".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {},
                "required": []
            }),
        },
        McpTool {
            name: "pass_turn".to_string(),
            description: "Pass the current player's turn".to_string(),
            input_schema: json!({
                "type": "object",
                "properties": {
                    "player_id": {
                        "type": "integer",
                        "description": "The ID of the player passing (0-3)"
                    }
                },
                "required": ["player_id"]
            }),
        },
    ];

    Some(create_success_response(
        request.id.clone(),
        json!({ "tools": tools }),
    ))
}

fn handle_tool_call(request: &JsonRpcRequest, game_state: &Arc<Mutex<GameState>>) -> Option<String> {
    let params = request.params.as_ref()?;
    let tool_call: McpToolCall = match serde_json::from_value(params.clone()) {
        Ok(call) => call,
        Err(_) => {
            return Some(create_error_response(
                request.id.clone(),
                -32602,
                "Invalid params".to_string(),
            ))
        }
    };

    let result = match tool_call.name.as_str() {
        "get_game_state" => get_game_state(game_state),
        "make_move" => make_move(tool_call.arguments, game_state),
        "get_valid_moves" => get_valid_moves(tool_call.arguments, game_state),
        "reset_game" => reset_game(game_state),
        "simulate_turn" => simulate_turn(game_state),
        "pass_turn" => pass_turn(tool_call.arguments, game_state),
        _ => Err("Unknown tool".to_string()),
    };

    match result {
        Ok(content) => Some(create_success_response(
            request.id.clone(),
            json!({ "content": [{ "type": "text", "text": content }] }),
        )),
        Err(error) => Some(create_error_response(
            request.id.clone(),
            -32000,
            error,
        )),
    }
}

fn get_game_state(game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let state = game_state.lock().unwrap();

    // Hide human player's hand for testing fairness
    let mut players_info = Vec::new();
    for (i, player) in state.players.iter().enumerate() {
        let hand = if i == 0 {
            // Hide human hand
            vec![]
        } else {
            player.hand.clone()
        };

        players_info.push(json!({
            "id": player.id,
            "type": player.player_type,
            "team": player.team,
            "hand_size": player.hand.len(),
            "hand": hand,
            "is_out": player.is_out,
            "pip_count": player.pip_count()
        }));
    }

    let response = json!({
        "players": players_info,
        "chain": state.chain.dominoes,
        "current_player": state.current_player,
        "phase": state.phase,
        "score": {
            "team_a": state.score.team_a,
            "team_b": state.score.team_b
        },
        "chain_ends": {
            "left": state.chain.left_end(),
            "right": state.chain.right_end()
        },
        "next_game_points": state.next_game_points
    });

    Ok(serde_json::to_string_pretty(&response).unwrap())
}

fn make_move(args: Option<Value>, game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let args = args.ok_or("Missing arguments")?;

    let player_id: usize = args["player_id"].as_u64().ok_or("Invalid player_id")? as usize;
    let domino_left: u8 = args["domino_left"].as_u64().ok_or("Invalid domino_left")? as u8;
    let domino_right: u8 = args["domino_right"].as_u64().ok_or("Invalid domino_right")? as u8;
    let position_str = args["position"].as_str().ok_or("Invalid position")?;
    let flipped: bool = args["flipped"].as_bool().ok_or("Invalid flipped")?;

    let position = match position_str {
        "left" => PlayPosition::Left,
        "right" => PlayPosition::Right,
        _ => return Err("Position must be 'left' or 'right'".to_string()),
    };

    let domino = Domino::new(domino_left, domino_right);
    let play = DominoPlay::new(domino, position, flipped);

    let mut state = game_state.lock().unwrap();
    state.make_move(player_id, play)?;

    Ok(format!("Move executed successfully. Player {} played {}|{}",
              player_id, domino_left, domino_right))
}

fn get_valid_moves(args: Option<Value>, game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let args = args.ok_or("Missing arguments")?;
    let player_id: usize = args["player_id"].as_u64().ok_or("Invalid player_id")? as usize;

    let state = game_state.lock().unwrap();
    let valid_moves = state.get_valid_moves(player_id);

    let moves_json: Vec<Value> = valid_moves
        .iter()
        .map(|mov| {
            json!({
                "domino": {
                    "left": mov.domino.left,
                    "right": mov.domino.right
                },
                "position": match mov.position {
                    PlayPosition::Left => "left",
                    PlayPosition::Right => "right"
                },
                "flipped": mov.flipped
            })
        })
        .collect();

    let response = json!({
        "player_id": player_id,
        "valid_moves": moves_json,
        "count": valid_moves.len()
    });

    Ok(serde_json::to_string_pretty(&response).unwrap())
}

fn reset_game(game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let mut state = game_state.lock().unwrap();
    state.start_new_game();
    Ok("New game started successfully".to_string())
}

fn simulate_turn(game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let mut state = game_state.lock().unwrap();

    let current_player_id = state.current_player;
    let current_player = &state.players[current_player_id];

    if current_player.player_type != crate::game::state::PlayerType::Bot {
        return Err("Current player is not a bot".to_string());
    }

    if current_player.is_out {
        return Err("Current player is out of the game".to_string());
    }

    if let Some(bot_move) = BotAI::calculate_move(&state, current_player_id) {
        state.make_move(current_player_id, bot_move)?;
        Ok(format!("Bot {} made a move", current_player_id))
    } else if BotAI::should_pass(&state, current_player_id) {
        state.pass_turn(current_player_id)?;
        Ok(format!("Bot {} passed", current_player_id))
    } else {
        Err("Bot is in an invalid state".to_string())
    }
}

fn pass_turn(args: Option<Value>, game_state: &Arc<Mutex<GameState>>) -> Result<String, String> {
    let args = args.ok_or("Missing arguments")?;
    let player_id: usize = args["player_id"].as_u64().ok_or("Invalid player_id")? as usize;

    let mut state = game_state.lock().unwrap();
    state.pass_turn(player_id)?;

    Ok(format!("Player {} passed their turn", player_id))
}

fn create_success_response(id: Option<Value>, result: Value) -> String {
    let response = JsonRpcResponse {
        jsonrpc: "2.0".to_string(),
        result: Some(result),
        error: None,
        id,
    };

    serde_json::to_string(&response).unwrap()
}

fn create_error_response(id: Option<Value>, code: i32, message: String) -> String {
    let response = JsonRpcResponse {
        jsonrpc: "2.0".to_string(),
        result: None,
        error: Some(JsonRpcError {
            code,
            message,
            data: None,
        }),
        id,
    };

    serde_json::to_string(&response).unwrap()
}