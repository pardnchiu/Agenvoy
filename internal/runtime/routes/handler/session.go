package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/agents/exec"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
	sessionmanager "github.com/pardnchiu/agenvoy/internal/session"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	configstatus "github.com/pardnchiu/agenvoy/internal/session/config/status"
	sessionhistory "github.com/pardnchiu/agenvoy/internal/session/history"
	sessionlog "github.com/pardnchiu/agenvoy/internal/session/log"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
)

type SessionInfo struct {
	ID     string `json:"id"`
	SelfID string `json:"self_id"`
	Name   string `json:"name"`
	State  string `json:"state"`
	Model  string `json:"model"`
	Count  int    `json:"count"`
}

func ListSessions() gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := c.DefaultQuery("filter", "all")

		dirs, err := go_pkg_filesystem_reader.ListDirs(filesystem.SessionsDir)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"sessions": []SessionInfo{}})
			return
		}

		type entry struct {
			info     SessionInfo
			activeAt time.Time
		}

		rows, err := historystore.ListSessionRows(c.Request.Context())
		if err != nil {
			slog.Warn("historystore.ListSessionRows",
				slog.String("error", err.Error()))
		}
		counts := interactive.ActiveCounts()

		entries := make([]entry, 0, len(dirs))
		for _, dir := range dirs {
			sid := dir.Name
			if strings.HasPrefix(sid, ".") || sid == "jarvis" {
				continue
			}

			status := configstatus.FromCount(counts[sid])

			switch filter {
			case "active":
				if status.State != configstatus.StatusOnline {
					continue
				}
			case "permanent":
				if strings.HasPrefix(sid, "temp-") {
					continue
				}
			case "temporary":
				if !strings.HasPrefix(sid, "temp-") {
					continue
				}
			}

			row := rows[sid]
			model := row.Model
			if model == "" {
				model = configbot.DefaultModel
			}

			entries = append(entries, entry{
				info: SessionInfo{
					ID:     sid,
					SelfID: row.SelfID,
					Name:   row.Name,
					State:  status.State,
					Model:  model,
					Count:  status.Count,
				},
				activeAt: lastActiveAt(sid),
			})
		}

		slices.SortStableFunc(entries, func(a, b entry) int {
			return b.activeAt.Compare(a.activeAt)
		})

		list := make([]SessionInfo, 0, len(entries))
		for _, e := range entries {
			list = append(list, e.info)
		}

		c.JSON(http.StatusOK, gin.H{"sessions": list})
	}
}

func lastActiveAt(sessionID string) time.Time {
	if info, err := os.Stat(filesystem.ActionLogPath(sessionID)); err == nil {
		return info.ModTime()
	}
	if info, err := os.Stat(filesystem.SessionDir(sessionID)); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}

func CreateSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Prefix string `json:"prefix"`
		}
		_ = c.ShouldBindJSON(&body)
		prefix := strings.TrimSpace(body.Prefix)
		if prefix == "" {
			prefix = "cli-"
		}

		sid, err := sessionmanager.New(prefix)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"session_id": sid})
	}
}

func sessionDetail(sid string) gin.H {
	selfID, name, role := configbot.GetPersona(sid)
	model, reasoning := configbot.GetModel(sid)
	levels := reasoningLevels()
	if !slices.Contains(levels, reasoning) {
		reasoning = go_llm_router.ReasoningDefault.String()
	}
	status := configstatus.Get(sid)
	return gin.H{
		"id":        sid,
		"self_id":   selfID,
		"name":      name,
		"role":      role,
		"state":     status.State,
		"model":     model,
		"reasoning": reasoning,
		"levels":    levels,
		"count":     status.Count,

		// ! will deprecate in the future
		"rule": role,
	}
}

func GetSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, ok := sessionParam(c)
		if !ok {
			return
		}
		out := sessionDetail(sid)
		if c.Query("chat") == "1" {
			limit, err := strconv.Atoi(c.DefaultQuery("limit", "0"))
			if err != nil || limit < 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": msg.New(msg.Invalid, "limit", "must be a non-negative integer").Error()})
				return
			}
			content, err := sessionChatLog(sid)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if limit > 0 {
				content, out["chat_before"] = sessionlog.Page(content, c.Query("before"), limit, func(task string) bool {
					return go_pkg_filesystem_reader.Exists(filesystem.PendingMetaPath(sid, task))
				})
			}
			out["chat"] = content
		}
		if c.Query("usage") == "1" {
			periods, err := sessionUsage(sid)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			out["usage"] = periods
		}
		c.JSON(http.StatusOK, out)
	}
}

func UpdateSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, ok := sessionParam(c)
		if !ok {
			return
		}

		var body struct {
			SelfID    *string `json:"self_id"`
			Name      *string `json:"name"`
			Role      *string `json:"role"`
			Model     *string `json:"model"`
			Reasoning *string `json:"reasoning"`

			// ! will deprecate in the future
			Rule *string `json:"rule"` // * keep this for older version compatibility
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		model := ""
		if body.Model != nil {
			model = strings.TrimSpace(*body.Model)
			if model == "" {
				model = configbot.DefaultModel
			}
			if model != configbot.DefaultModel && !registeredModel(model) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "unknown model: " + model})
				return
			}
		}

		reasoning := ""
		if body.Reasoning != nil {
			reasoning = strings.TrimSpace(*body.Reasoning)
			levels := reasoningLevels()
			if !slices.Contains(levels, reasoning) {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("reasoning must be one of %v", levels)})
				return
			}
		}

		if body.SelfID != nil || body.Name != nil || body.Role != nil || body.Rule != nil {
			selfID, name, role := configbot.GetPersona(sid)
			if body.SelfID != nil {
				selfID = strings.TrimSpace(*body.SelfID)
			}
			if body.Name != nil {
				name = *body.Name
			}
			if body.Role != nil {
				role = *body.Role
			}

			// ! will deprecate in the future
			if body.Rule != nil {
				role = *body.Rule
			}

			if err := historystore.ValidSelfID(selfID); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := configbot.SavePersona(sid, selfID, name, role); err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, historystore.ErrDuplicateSelfID) {
					status = http.StatusConflict
				}
				c.JSON(status, gin.H{"error": err.Error()})
				return
			}
		}

		if model != "" || reasoning != "" {
			configbot.SetModel(sid, model, reasoning)
		}

		c.JSON(http.StatusOK, sessionDetail(sid))
	}
}

func registeredModel(name string) bool {
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return false
	}
	return slices.ContainsFunc(cfg.Models, func(m config.ModelEntry) bool { return m.Name == name })
}

func DeleteSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, ok := sessionParam(c)
		if !ok {
			return
		}

		if db := torii.DB(torii.DBSessionHist); db != nil {
			if keys := db.Keys(c.Request.Context(), sid+":*"); len(keys) > 0 {
				db.Del(c.Request.Context(), keys...)
			}
		}
		if err := historystore.Clear(sid); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if err := historystore.DeleteSession(c.Request.Context(), sid); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		sessionhistory.ClearMutex(sid)
		exec.ClearSteer(sid)
		if err := os.RemoveAll(filesystem.SessionDir(sid)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
