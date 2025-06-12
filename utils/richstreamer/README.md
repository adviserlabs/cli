# Rich Streamer Utility

A utility library for parsing and displaying rich text streams with interactive terminal UI using Bubbletea and Lipgloss.

## Features

- **Rich Payload Parsing**: Automatically parses `<sky-payload>` wrapped content with Rich markup
- **Interactive Display**: Shows spinning progress indicators and real-time updates
- **Error Handling**: Detects and highlights errors in the stream
- **Clean Termination**: Graceful handling of stream completion

## Usage

### Simple Usage

```go
import "github.com/adviserlabs/cli/golang/utils/richstreamer"

// Stream an HTTP response body with rich parsing
err := richstreamer.StreamWithRichParsing(resp.Body)
if err != nil {
    log.Error("Streaming failed:", err)
}
```

### Advanced Usage

```go
// Create a custom streamer with configuration
streamer := richstreamer.NewStreamer(reader)
streamer.SetShowLogs(true)
streamer.SetMaxLogs(20)

// Run with Bubbletea program
program := tea.NewProgram(streamer)
finalModel, err := program.Run()
```

## Supported Rich Markup

The streamer automatically parses these rich payload types:

- `<rich_init>` - Initialization messages (🚀)
- `<rich_update>` - Progress updates (⏳)  
- `<rich_start>` - Start notifications (▶️)
- `<rich_exit>` - Completion messages (✅)

Rich text formatting like `[bold cyan]text[/]` is automatically converted to styled terminal output.

## Example Output

Instead of seeing raw markup like:
```
<sky-payload>"<rich_init>[bold cyan]Running setup[/]</rich_init>"</sky-payload>
```

You'll see beautifully formatted:
```
⏳ Running setup

🚀 Running setup
✓ Setup detached.
✅ Task completed
```

## Integration

This utility is already integrated into:
- `cluster create` command for real-time cluster creation progress
- Can be easily added to any command that streams rich content

## Controls

- `q` or `Ctrl+C` - Quit the streaming display
- Automatically exits when stream completes