package handler

import (
	"net/http"
	"os/exec"

	"github.com/gin-gonic/gin"

	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

func ClaudeLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		bin, err := exec.LookPath("claude")
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": utilsmsg.New(utilsmsg.NotFound, "claude", "not in PATH; install Claude Code first").Error()})
			return
		}
		runInTerminal(c, []string{bin, "auth", "login"})
	}
}
