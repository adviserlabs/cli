package richstreamer

import (
	"bufio"
	"io"
)

// StreamRealtime processes an HTTP response stream in real-time with stateful rich formatting
// This handles the case where lines arrive over time and progress should overwrite
func StreamRealtime(reader io.Reader) error {
	streamer := NewStatefulStreamer()
	scanner := bufio.NewScanner(reader)
	
	// Process each line as it arrives
	for scanner.Scan() {
		line := scanner.Text()
		streamer.ProcessLine(line)
	}
	
	// Complete any pending progress line
	streamer.Finish()
	
	if err := scanner.Err(); err != nil {
		return err
	}
	
	return nil
}