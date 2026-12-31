package tool

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/agents"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	"github.com/pardnchiu/agenvoy/internal/tools"
	"github.com/pardnchiu/agenvoy/internal/tools/command"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
)

func Call() gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("tool_name")

		args := map[string]any{}
		if err := c.ShouldBindJSON(&args); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg.Wrap(msg.Invalid, "gin: ShouldBindJSON", "", err).Error()})
			return
		}
		if args == nil {
			args = map[string]any{}
		}
		raw, err := json.Marshal(args)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg.Wrap(msg.Internal, "json: Marshal", name, err).Error()})
			return
		}

		workDir, err := filesystem.RealHome()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		executor, err := tools.NewExecutor(workDir, "api-"+utils.UUID(), agents.Scanner())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if !slices.ContainsFunc(executor.AllTools, func(one go_llm_router.Tool) bool { return one.Function.Name == name }) {
			c.JSON(http.StatusNotFound, gin.H{"error": msg.New(msg.NotFound, "tool", "%q", name).Error()})
			return
		}

		restricted := append(command.RestrictedRunCommand(name, string(raw)), boundary.Restricted(executor.SessionID, workDir, name, string(raw))...)
		if len(restricted) > 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": msg.New(msg.Denied, name, "needs the user's confirmation, which this endpoint cannot ask for: %s", strings.Join(restricted, ", ")).Error()})
			return
		}
		var params struct {
			Network bool `json:"network"`
		}
		if name == "run_command" && json.Unmarshal(raw, &params) == nil && params.Network {
			if cfg, err := config.Load(); err == nil && cfg.CommandNetOff {
				c.JSON(http.StatusForbidden, gin.H{"error": msg.New(msg.Denied, "network", "Command network is disabled by the user (/config → Command network)").Error()})
				return
			}
		}

		result, err := tools.Execute(c.Request.Context(), executor, name, raw)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"result": result})
	}
}
