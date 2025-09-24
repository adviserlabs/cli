package uniqueid

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"
)

// generateUniqueID creates a unique identifier using timestamp, nanoseconds, PID, and random bytes
func Generate() string {
	now := time.Now()
	timestamp := now.Unix()
	nanoseconds := now.Nanosecond()
	pid := os.Getpid()
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	return fmt.Sprintf("%d-%d-%d-%s", timestamp, nanoseconds, pid, hex.EncodeToString(randomBytes))
}
