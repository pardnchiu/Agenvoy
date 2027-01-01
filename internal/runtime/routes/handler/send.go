package handler

import (
	"cmp"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pardnchiu/agenvoy/internal/app"
)

type Request struct {
	Content          string   `json:"content"`
	Stream           bool     `json:"stream,omitempty"`
	SessionID        string   `json:"session_id,omitempty"`
	Model            string   `json:"model,omitempty"`
	Reasoning        string   `json:"reasoning,omitempty"`
	ExcludeTools     []string `json:"exclude_tools,omitempty"`
	WorkDir          string   `json:"work_dir,omitempty"`
	TaskHash         string   `json:"task_hash,omitempty"`
	Mode             int      `json:"mode,omitempty"`
	Role             string   `json:"role,omitempty"`
	Chat             *bool    `json:"chat,omitempty"`
	AllowEdit        *bool    `json:"allow_edit,omitempty"`
	SkipSystemPrompt bool     `json:"skip_system_prompt,omitempty"`
	SkipTool         bool     `json:"skip_tool,omitempty"`
	PlainText        *bool    `json:"plain_text,omitempty"`

	// ! will deprecate in the future
	Rule           string `json:"rule,omitempty"`
	EnableEdit     *bool  `json:"enable_edit,omitempty"`
	Persist        *bool  `json:"persist,omitempty"`
	EnableMarkdown *bool  `json:"enable_markdown,omitempty"` // NOTE: 增加關閉 Markdown
}

func Send() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Request
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		chat := cmp.Or(req.Chat, req.Persist)
		plainText := req.EnableMarkdown != nil && !*req.EnableMarkdown
		if req.PlainText != nil {
			plainText = *req.PlainText
		}
		sessionID, events, err := app.Send(context.WithoutCancel(c.Request.Context()), app.SendInput{
			Content:      req.Content,
			SessionID:    req.SessionID,
			Chat:         chat != nil && *chat,
			Model:        req.Model,
			Reasoning:    req.Reasoning,
			WorkDir:      req.WorkDir,
			TaskHash:     req.TaskHash,
			Role:         cmp.Or(req.Role, req.Rule),
			ExcludeTools: req.ExcludeTools,
			PlainText:    plainText,
			AllowEdit:    cmp.Or(req.AllowEdit, req.EnableEdit),
			Mode:         req.Mode,

			SkipSystemPrompt: req.SkipSystemPrompt,
			SkipTool:         req.SkipTool,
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
