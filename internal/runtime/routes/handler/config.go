package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	"github.com/pardnchiu/agenvoy/internal/startup"
)

const maxReplyLang = 64

var computerUseBusy atomic.Bool

func GetConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Param("target") {
		case "startup":
			c.JSON(http.StatusOK, gin.H{"enabled": startup.State(), "installed": startup.Enabled()})
		case "system":
			c.JSON(http.StatusOK, gin.H{
				"reply_lang": filesystem.GetReplyLang(),
				"languages":  filesystem.ReplyLangOptions(),
			})
		case "reply_lang":
			c.JSON(http.StatusOK, gin.H{
				"reply_lang": filesystem.GetReplyLang(),
				"name":       filesystem.ReplyLangName(filesystem.GetReplyLang()),
				"directive":  filesystem.ReplyLangDirective(),
			})
		case "output_dir":
			c.JSON(http.StatusOK, gin.H{
				"output_dir": filesystem.ConfigOutputDir,
				"resolved":   filesystem.OutputDir(),
			})
		case "official_guide":
			cfg, err := config.Load()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"enabled": cfg.OfficialGuideOn})
		case "computer_use":
			c.JSON(http.StatusOK, gin.H{
				"supported": mcp.ComputerUseSupported(),
				"enabled":   mcp.ComputerUseEnabled(),
				"busy":      computerUseBusy.Load(),
			})
		case "security":
			cfg, err := config.Load()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"command_network": !cfg.CommandNetOff,
				"hook_network":    !cfg.HookNetOff,
				"lan_access":      configs.LAN_ENABLED && cfg.LANAccess,
				"lan_available":   configs.LAN_ENABLED,
				"lan_allowlist":   append([]string{}, cfg.LANAllowlist...),
			})
		case "skill_source":
			cfg, err := config.Load()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			disabled := cfg.SkillSourceOff
			if disabled == nil {
				disabled = []string{}
			}
			c.JSON(http.StatusOK, gin.H{"sources": runtime.SkillSources, "disabled": disabled})
		default:
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown config target"})
		}
	}
}

func SetConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Param("target") {
		case "startup":
			setStartup(c)
		case "system":
			setSystemConfig(c)
		case "output_dir":
			setOutputDir(c)
		case "official_guide":
			setOfficialGuide(c)
		case "computer_use":
			setComputerUse(c)
		case "security":
			setSecurity(c)
		case "skill_source":
			setSkillSource(c)
		default:
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown config target"})
		}
	}
}

func setStartup(c *gin.Context) {
	var body struct {
		Enable *bool `json:"enable"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.Enable == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enable is required"})
		return
	}

	var (
		detail string
		err    error
	)
	if *body.Enable {
		detail, err = startup.Enable()
	} else {
		detail, err = startup.Disable()
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "enabled": startup.State(), "installed": startup.Enabled(), "detail": detail})
}

func setSystemConfig(c *gin.Context) {
	var body struct {
		ReplyLang *string `json:"reply_lang"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.ReplyLang == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reply_lang is required"})
		return
	}

	lang := filesystem.CanonicalReplyLang(*body.ReplyLang)
	if len(lang) > maxReplyLang {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reply_lang is too long"})
		return
	}
	if strings.ContainsAny(lang, "\n\r") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reply_lang cannot contain a line break"})
		return
	}

	dic, err := config.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dic["reply_lang"] = lang
	if err := config.Write(dic); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	filesystem.SetReplyLang(lang)

	c.JSON(http.StatusOK, gin.H{"ok": true, "reply_lang": lang})
}

func setOutputDir(c *gin.Context) {
	var body struct {
		OutputDir *string `json:"output_dir"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.OutputDir == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "output_dir is required"})
		return
	}

	raw := strings.TrimSpace(*body.OutputDir)
	if strings.ContainsAny(raw, "\n\r") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "output_dir cannot contain a line break"})
		return
	}
	resolved, err := filesystem.ResolveOutputDir(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dic, err := config.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dic["output_dir"] = raw
	if err := config.Write(dic); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	filesystem.ConfigOutputDir = raw

	c.JSON(http.StatusOK, gin.H{"ok": true, "output_dir": raw, "resolved": resolved})
}

func setOfficialGuide(c *gin.Context) {
	var body struct {
		Enable *bool `json:"enable"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.Enable == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enable is required"})
		return
	}

	dic, err := config.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dic["official_guide_enabled"] = *body.Enable
	if err := config.Write(dic); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "enabled": *body.Enable})
}

func setComputerUse(c *gin.Context) {
	var body struct {
		Enable *bool `json:"enable"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg.Wrap(msg.Invalid, "gin: ShouldBindJSON", "", err).Error()})
		return
	}
	if body.Enable == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg.New(msg.Invalid, "enable", "required").Error()})
		return
	}
	if !mcp.ComputerUseSupported() {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg.New(msg.Invalid, "computer use", "not supported on this platform").Error()})
		return
	}
	if !computerUseBusy.CompareAndSwap(false, true) {
		c.JSON(http.StatusConflict, gin.H{"error": msg.New(msg.Conflict, "computer use", "another enable or disable is in progress").Error()})
		return
	}
	defer computerUseBusy.Store(false)

	m := mcp.Manager()
	if !*body.Enable {
		if err := mcp.DisableComputerUse(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if m != nil {
			m.Disconnect(mcp.COMPUTER_USE_SERVER)
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "enabled": false})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := mcp.EnableComputerUse(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if m != nil {
		if err := m.ReconnectServer(ctx, mcp.COMPUTER_USE_SERVER); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "enabled": true})
}

func setSkillSource(c *gin.Context) {
	var body struct {
		Disabled *[]string `json:"disabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.Disabled == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "disabled is required"})
		return
	}

	for _, name := range *body.Disabled {
		if !slices.Contains(runtime.SkillSources, name) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unknown skill source: " + name})
			return
		}
	}
	disabled := []string{}
	for _, name := range runtime.SkillSources {
		if slices.Contains(*body.Disabled, name) {
			disabled = append(disabled, name)
		}
	}

	dic, err := config.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dic["skill_source_disabled"] = disabled
	if err := config.Write(dic); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if scanner := agents.Scanner(); scanner != nil {
		scanner.Scan()
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "disabled": disabled})
}

func setSecurity(c *gin.Context) {
	var body struct {
		CommandNetwork *bool     `json:"command_network"`
		HookNetwork    *bool     `json:"hook_network"`
		LANAccess      *bool     `json:"lan_access"`
		LANAllowlist   *[]string `json:"lan_allowlist"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.CommandNetwork == nil && body.HookNetwork == nil && body.LANAccess == nil && body.LANAllowlist == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "command_network, hook_network, lan_access or lan_allowlist is required"})
		return
	}

	dic, err := config.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if body.CommandNetwork != nil {
		dic["command_network_disabled"] = !*body.CommandNetwork
	}
	if body.HookNetwork != nil {
		dic["hook_network_disabled"] = !*body.HookNetwork
	}
	if (body.LANAccess != nil || body.LANAllowlist != nil) && !configs.LAN_ENABLED {
		c.JSON(http.StatusForbidden, gin.H{"error": "[Denied] lan_access: this build has no LAN access; rebuild with make app ENABLE_LAN=1"})
		return
	}
	if body.LANAccess != nil {
		dic["lan_access_enabled"] = *body.LANAccess
	}
	if body.LANAllowlist != nil {
		list, err := config.NormalizeLANAllowlist(*body.LANAllowlist)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		dic["lan_allowlist"] = list
	}
	if err := config.Write(dic); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
