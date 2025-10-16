use std::env;
use std::process::Command;

mod game;
mod ui;
mod mcp;

use bevy::prelude::*;
use bevy::render::settings::{WgpuSettings, Backends, WgpuFeatures};
use bevy::render::RenderPlugin;
use game::{GamePlugin, state::GameEvent};
use ui::UiPlugin;

fn check_display_server() -> bool {
    // Check if we're in a headless environment
    if env::var("DISPLAY").is_err() && env::var("WAYLAND_DISPLAY").is_err() {
        return false;
    }

    // Try to check if X server is actually responsive
    if let Ok(display) = env::var("DISPLAY") {
        if !display.is_empty() {
            // Try a simple xdpyinfo command to test X connection
            if let Ok(output) = Command::new("xdpyinfo").output() {
                return output.status.success();
            }
        }
    }

    // If we have WAYLAND_DISPLAY set, assume it might work
    if let Ok(wayland) = env::var("WAYLAND_DISPLAY") {
        if !wayland.is_empty() {
            return true;
        }
    }

    // Default to trying anyway if DISPLAY is set
    env::var("DISPLAY").is_ok()
}

fn main() {
    let args: Vec<String> = env::args().collect();

    if args.len() > 1 && args[1] == "--mcp-server" {
        // Run in MCP server mode
        mcp::run_server();
    } else {
        // Check if we're in WSL2 - GUI mode often crashes due to limited graphics support
        if env::var("WSL_DISTRO_NAME").is_ok() {
            eprintln!("WARNING: Running in WSL2 environment.");
            eprintln!();
            eprintln!("WSL2 has limited graphics support and the GUI may crash with software rendering.");
            eprintln!("It is STRONGLY RECOMMENDED to run in MCP server mode instead:");
            eprintln!();
            eprintln!("  {} --mcp-server", args.get(0).unwrap_or(&"tudomino".to_string()));
            eprintln!();
            eprintln!("This provides a stable, headless interface for the game.");
            eprintln!();
            eprintln!("Press Ctrl+C now to cancel, or wait 5 seconds to attempt GUI mode anyway...");
            eprintln!("(Note: GUI mode will likely crash)");
            std::thread::sleep(std::time::Duration::from_secs(5));
        }

        // Check display environment
        if !check_display_server() {
            eprintln!("ERROR: No display server detected!");
            eprintln!();
            eprintln!("TuDomino requires a graphical environment to run.");
            eprintln!();
            eprintln!("If you're using WSL2:");
            eprintln!("  1. Make sure you're running Windows 11 with WSLg support");
            eprintln!("  2. Or install an X server like VcXsrv or Xming on Windows");
            eprintln!("  3. Set DISPLAY environment variable (e.g., export DISPLAY=:0)");
            eprintln!();
            eprintln!("Alternatively, run in MCP server mode:");
            eprintln!("  {} --mcp-server", args.get(0).unwrap_or(&"tudomino".to_string()));
            std::process::exit(1);
        }

        // Force Wayland in WSL2 if both are available
        // WSLg uses Wayland internally, trying to use X11 can cause issues
        if env::var("WAYLAND_DISPLAY").is_ok() && env::var("WSL_DISTRO_NAME").is_ok() {
            env::remove_var("DISPLAY");
        }

        // Run the GUI game
        // Configure rendering with fallback options for WSL2
        let mut wgpu_settings = WgpuSettings::default();

        // Use Vulkan for WSL2 Wayland, it's more compatible
        wgpu_settings.backends = Some(Backends::VULKAN);

        // Disable features that might cause issues with software rendering
        wgpu_settings.features = WgpuFeatures::default();

        // Allow lower power for better compatibility
        wgpu_settings.power_preference = bevy::render::settings::PowerPreference::LowPower;

        // Disable some limits that might cause issues
        wgpu_settings.constrained_limits = None;

        App::new()
            .add_plugins(DefaultPlugins
                .set(WindowPlugin {
                    primary_window: Some(Window {
                        title: "TuDomino - Domino Game".into(),
                        resolution: (1200.0, 800.0).into(),
                        resizable: true,
                        present_mode: bevy::window::PresentMode::AutoVsync,
                        ..default()
                    }),
                    ..default()
                })
                .set(RenderPlugin {
                    render_creation: bevy::render::settings::RenderCreation::Automatic(wgpu_settings),
                    ..default()
                })
            )
            .add_event::<GameEvent>()
            .add_plugins(GamePlugin)
            .add_plugins(UiPlugin)
            .run();
    }
}