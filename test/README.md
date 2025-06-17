# Test Directory

This directory contains tests and utilities for verifying the CLI functionality.

## Rich Streamer Tests

### `test_richstreamer.go`
Basic test that verifies the rich streaming library can parse sky-payload content correctly.

```bash
go run test/test_richstreamer.go
```

### `test_integration.go` 
Simple integration test to verify the richstreamer package can be imported and used.

```bash
go run test/test_integration.go
```

### `verify_integration.go`
Comprehensive test that uses the exact output format from `adviser run` to verify rich streaming works correctly.

```bash
go run test/verify_integration.go
```

### `test_progress.go`
Demo showing progress line behavior with delays to visualize overwriting.

```bash
go run test/test_progress.go
```

### `test_progress_stream.go`
Tests the complete stream processing with progress line overwriting functionality.

```bash
go run test/test_progress_stream.go
```

## Usage

Run all tests:
```bash
for test in test/*.go; do
    echo "=== Running $test ==="
    go run "$test"
    echo
done
```

## Expected Results

When the rich streaming is working correctly, you should see:
- ℹ️ for INFO lines (styled and cleaned up)
- 🚀 for initialization (`rich_init`)
- ⏳ for progress updates (`rich_update`) that overwrite each other
- ▶️ for start notifications (`rich_start`)
- ✅ for completion (`rich_exit`)
- Raw tables and other content preserved unchanged

If you see raw `<sky-payload>` markup, there's an integration or build issue.