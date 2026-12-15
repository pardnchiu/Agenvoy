package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pardnchiu/agenvoy/internal/app"
)

type Request struct {
	Content        string   `json:"content"`
	Stream         bool     `json:"stream,omitempty"`
	SessionID      string   `json:"session_id,omitempty"`
	Model          string   `json:"model,omitempty"`
	Reasoning      string   `json:"reasoning,omitempty"`
	ExcludeTools   []string `json:"exclude_tools,omitempty"`
	Persist        bool     `json:"persist,omitempty"`
	Rule           string   `json:"rule,omitempty"`
	WorkDir        string   `json:"work_dir,omitempty"`
	Skill          string   `json:"skill,omitempty"`
	TaskHash       string   `json:"task_hash,omitempty"`
	Mode           int      `json:"mode,omitempty"`
	EnableEdit     *bool    `json:"enable_edit,omitempty"`     // NOTE: 改為預設唯讀模式
	EnableMarkdown *bool    `json:"enable_markdown,omitempty"` // NOTE: 增加關閉 Markdown
}

func Send() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Request
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		sessionID, events, err := app.Send(context.WithoutCancel(c.Request.Context()), app.SendInput{
			Content:      req.Content,
			SessionID:    req.SessionID,
			Persist:      req.Persist,
			Model:        req.Model,
			Reasoning:    req.Reasoning,
			WorkDir:      req.WorkDir,
			Skill:        req.Skill,
			TaskHash:     req.TaskHash,
			Rule:         req.Rule,
			ExcludeTools: req.ExcludeTools,
			PlainText:    req.EnableMarkdown != nil && !*req.EnableMarkdown,
			EnableEdit:   req.EnableEdit,
			Mode:         req.Mode,
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if events == nil {
			c.JSON(http.StatusOK, gin.H{"session_id": sessionID})
			return
		}

		if req.Stream {
			sendSSE(c, sessionID, req.Content, events)
		} else {
			sendResult(c, sessionID, req.Content, events)
		}
		drainEvents(events)
	}
}
