package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
)

func PathHash(workDir string) string {
	if workDir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(workDir))
	return hex.EncodeToString(sum[:16])
}
