package xray

import (
	"bytes"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/mhsanaei/3x-ui/v3/internal/logger"
)

// Compiled once at package load: Write runs on every line Xray emits, so
// recompiling these per write is wasted work.
var (
	crashRegex   = regexp.MustCompile(`(?im)^(panic:|fatal error:|exception 0x)`)
	logLineRegex = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{6}) \[([^\]]+)\] (.+)$`)
)

// NewLogWriter returns a new LogWriter for processing Xray log output.
func NewLogWriter() *LogWriter {
	return &LogWriter{}
}

// LogWriter processes and filters log output from the Xray process, handling crash detection and message filtering.
type LogWriter struct {
	mu          sync.RWMutex
	lastLine    string
	failureLine string
	crash       []byte
	prefix      string
}

// LastLine returns the most recently processed Xray log line. It is safe for
// concurrent use: Process.GetResult reads it from a different goroutine than the
// one Xray drives Write from.
func (lw *LogWriter) LastLine() string {
	lw.mu.RLock()
	defer lw.mu.RUnlock()
	return lw.lastLine
}

func (lw *LogWriter) setLastLine(line string) {
	lw.mu.Lock()
	lw.lastLine = line
	lw.mu.Unlock()
}

// FailureLine retains the useful diagnostic when later output contains only
// startup chatter or stack frames. Each process gets its own writer.
func (lw *LogWriter) FailureLine() string {
	lw.mu.RLock()
	defer lw.mu.RUnlock()
	return lw.failureLine
}

func (lw *LogWriter) setFailureLine(line string) {
	const maxDiagnostic = 4096
	line = strings.ToValidUTF8(line, "�")
	line = strings.ToValidUTF8(line[:min(len(line), maxDiagnostic)], "�")
	lw.mu.Lock()
	lw.failureLine = line
	lw.mu.Unlock()
}

// Write processes and filters log output from the Xray process, handling crash detection and message filtering.
func (lw *LogWriter) Write(m []byte) (n int, err error) {
	// Convert the data to a string
	message := strings.TrimSpace(string(m))
	msgLowerAll := strings.ToLower(message)

	// Suppress noisy Windows process-kill signal that surfaces as exit status 1
	if runtime.GOOS == "windows" && strings.Contains(msgLowerAll, "exit status 1") {
		return len(m), nil
	}

	if lw.captureCrash(m) {
		return len(m), nil
	}

	messages := strings.SplitSeq(message, "\n")

	for msg := range messages {
		matches := logLineRegex.FindStringSubmatch(msg)

		if len(matches) > 3 {
			level := matches[2]
			msgBody := matches[3]
			msgBodyLower := strings.ToLower(msgBody)

			if strings.Contains(msgBodyLower, "tls handshake error") ||
				strings.Contains(msgBodyLower, "connection ends") {
				logger.Debug("XRAY: " + msgBody)
				lw.setLastLine("")
				continue
			}

			if strings.Contains(msgBodyLower, "failed") || level == "Error" {
				lw.setFailureLine(msgBody)
				logger.Error("XRAY: " + msgBody)
			} else {
				switch level {
				case "Debug":
					logger.Debug("XRAY: " + msgBody)
				case "Info":
					logger.Info("XRAY: " + msgBody)
				case "Warning":
					logger.Warning("XRAY: " + msgBody)
				case "Error":
					logger.Error("XRAY: " + msgBody)
				default:
					logger.Debug("XRAY: " + msg)
				}
			}
			lw.setLastLine("")
		} else if msg != "" {
			msgLower := strings.ToLower(msg)

			if strings.Contains(msgLower, "tls handshake error") ||
				strings.Contains(msgLower, "connection ends") {
				logger.Debug("XRAY: " + msg)
				lw.setLastLine(msg)
				continue
			}

			if strings.Contains(msgLower, "failed") || strings.HasPrefix(msgLower, "error:") {
				lw.setFailureLine(msg)
				logger.Error("XRAY: " + msg)
			} else {
				logger.Debug("XRAY: " + msg)
			}
			lw.setLastLine(msg)
		}
	}

	return len(m), nil
}

// Retain only the first stack, bounded even when the runtime dumps many goroutines.
const maxCrashBytes = 256 << 10

func (lw *LogWriter) captureCrash(chunk []byte) bool {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	if len(lw.crash) == 0 {
		if lw.prefix != "" {
			chunk = append([]byte(lw.prefix), chunk...)
			lw.prefix = ""
		}
		loc := crashRegex.FindIndex(chunk)
		if loc == nil {
			// A pipe read can split the runtime header itself.
			if len(chunk) > 0 && chunk[len(chunk)-1] != '\n' {
				tail := chunk[bytes.LastIndexByte(chunk, '\n')+1:]
				if len(tail) < 13 && len(tail) > 0 {
					part := strings.ToLower(string(tail))
					if strings.HasPrefix("panic:", part) || strings.HasPrefix("fatal error:", part) || strings.HasPrefix("exception 0x", part) {
						lw.prefix = string(tail)
					}
				}
			}
			return false
		}
		chunk = chunk[loc[0]:]
	}
	prev := len(lw.crash)
	lw.crash = append(lw.crash, chunk[:min(len(chunk), maxCrashBytes-prev)]...)
	if prev < 4096 {
		line, _, _ := bytes.Cut(lw.crash[:min(4096, len(lw.crash))], []byte{'\n'})
		lw.failureLine = strings.ToValidUTF8(string(line), "�")
		lw.lastLine = lw.failureLine
	}
	return true
}

func (lw *LogWriter) takeCrash() []byte {
	if lw == nil {
		return nil
	}
	lw.mu.Lock()
	defer lw.mu.Unlock()
	b := lw.crash
	lw.crash = nil
	lw.prefix = ""
	return b
}
