package main

import (
	"log"
	"os"
	"tudomino/mcp"
)

func main() {
	// Check command line arguments
	if len(os.Args) > 1 && os.Args[1] == "-mcp" {
		// Start MCP server mode
		log.Println("Starting TuDomino MCP Server...")
		mcp.StartServer()
	} else {
		// For now, default to MCP mode since GUI requires X11 dependencies
		log.Println("Starting TuDomino MCP Server (use -mcp flag explicitly)...")
		log.Println("GUI mode requires X11 development libraries that aren't available in this environment.")
		log.Println("To install them on Ubuntu/Debian: sudo apt-get install libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libgl1-mesa-dev")
		log.Println("For now, running in MCP server mode...")
		mcp.StartServer()
	}
}