package redfish

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"time"
)

// AuditEntry records a mutating tool invocation outcome.
type AuditEntry struct {
	Timestamp  time.Time `json:"timestamp"`
	Tool       string    `json:"tool"`
	TargetURI  string    `json:"target_uri"`
	Action     string    `json:"action"`
	Parameters string    `json:"parameters_hash"`
	Status     string    `json:"status"`
	TaskURI    string    `json:"task_uri,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// AuditLog writes a structured audit event to stderr logger.
func AuditLog(entry AuditEntry) {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	data, err := json.Marshal(entry)
	if err != nil {
		log.Printf("audit log marshal error: %v", err)
		return
	}
	log.Printf("audit %s", string(data))
}

func hashParams(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
