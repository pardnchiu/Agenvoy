package routes

import (
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/locale"
	"github.com/pardnchiu/agenvoy/internal/runtime/routes/handler"
	runtimerouteshandlerhook "github.com/pardnchiu/agenvoy/internal/runtime/routes/handler/hook"
	runtimerouteshandlertool "github.com/pardnchiu/agenvoy/internal/runtime/routes/handler/tool"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type lanState struct {
	nets       []*net.IPNet
	allowlist  []netip.Prefix
	restricted bool
	denied     sync.Map
}

var lan atomic.Pointer[lanState]

func SetLAN(nets []*net.IPNet, allowlist []netip.Prefix, restricted bool) {
	lan.Store(&lanState{nets: nets, allowlist: allowlist, restricted: restricted})
}

func inLAN(ip net.IP) bool {
	state := lan.Load()
	if ip == nil || state == nil {
		return false
	}
	return slices.ContainsFunc(state.nets, func(n *net.IPNet) bool { return n.Contains(ip) })
}

func remoteIP(c *gin.Context) net.IP {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		host = c.Request.RemoteAddr
	}
	return net.ParseIP(host)
}

func (s *lanState) listed(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	return slices.ContainsFunc(s.allowlist, func(p netip.Prefix) bool { return p.Contains(addr) })
}

func lanAllowed() gin.HandlerFunc {
	return func(c *gin.Context) {
		if utils.IsLoopback(c.Request.RemoteAddr) {
			c.Next()
			return
		}
		state := lan.Load()
		ip := remoteIP(c)
		if state == nil || len(state.nets) == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] remote address: LAN access is off", "type": "forbidden"}})
			return
		}
		if state.restricted && !state.listed(ip) {
			if _, logged := state.denied.LoadOrStore(ip.String(), true); !logged {
				slog.Warn("[Denied] remote address: not in the LAN allowlist", slog.String("ip", ip.String()))
			}
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] remote address: " + ip.String() + " is not in the LAN allowlist; add it in /config → LAN allowlist, or WebUI Config → System → LAN allowlist", "type": "forbidden"}})
			return
		}
		c.Next()
	}
}

func New() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(securityHeaders())
	r.Use(lanAllowed())
	r.Use(hostOnly())
	r.Use(cors())
	r.Use(sessionNames())

	pageIndex := registPage(r)

	r.GET("/v1/models", handler.ListModels())

	// * WebUI API
	r.POST("/v1/send", jsonOnly(), handler.Send())
	r.GET("/v1/log", handler.StreamMultiLog())
	r.GET("/v1/info/version", handler.GetVersion())
	r.GET("/v1/i18n", func(c *gin.Context) {
		lang, dic := locale.WebUI(c.Query("lang"))
		c.JSON(http.StatusOK, gin.H{"lang": lang, "dict": dic})
	})
	r.GET("/v1/daemon", localhostOnly(), handler.GetDaemonLog())
	r.GET("/v1/system/update", localhostOnly(), handler.GetSystemUpdate())
	r.POST("/v1/cmd/update", localhostOnly(), handler.SystemUpdate())

	r.POST("/v1/models", localhostOnly(), handler.AddModel())
	r.DELETE("/v1/models/*name", localhostOnly(), handler.RemoveModel())
	r.GET("/v1/model", localhostOnly(), handler.GetModelRouting())
	r.POST("/v1/model", localhostOnly(), handler.SetModelRouting())
	r.GET("/v1/model/audio", localhostOnly(), handler.ListAudioModels())
	r.GET("/v1/model/priority", localhostOnly(), handler.GetModelPriority())
	r.POST("/v1/model/priority", localhostOnly(), handler.SetModelPriority())
	r.POST("/v1/model/tier", localhostOnly(), handler.SetModelTier())

	r.GET("/v1/usage", localhostOnly(), handler.GetTotalUsage())

	r.GET("/v1/sessions", handler.ListSessions())
	r.POST("/v1/session", localhostOnly(), handler.CreateSession())
	r.GET("/v1/session/:session_id", localhostOnly(), handler.GetSession())
	r.POST("/v1/session/:session_id", localhostOnly(), handler.UpdateSession())
	r.DELETE("/v1/session/:session_id", localhostOnly(), handler.DeleteSession())
	r.POST("/v1/session/:session_id/memory", localhostOnly(), handler.SessionMemory())
	r.POST("/v1/session/:session_id/followup", localhostOnly(), handler.GetSessionFollowup())

	r.POST("/v1/session/:session_id/confirm/:confirm_hash", handler.ResolveToolConfirm())
	r.POST("/v1/session/:session_id/cancel/:task_hash", handler.CancelSessionTask())

	// * WebUI session task · pending file
	r.GET("/v1/session/:session_id/task", handler.ListSessionPending())
	r.GET("/v1/session/:session_id/task/:task_hash/questions", handler.GetSessionPendingQuestions())
	r.POST("/v1/session/:session_id/task/:task_hash/resume", handler.ResumeSessionPending())
	r.DELETE("/v1/session/:session_id/task/:task_hash", handler.DeleteSessionPending())

	// * WebUI session task · sqlite
	r.GET("/v1/session/:session_id/task/history", localhostOnly(), handler.ListTaskHistory())
	r.GET("/v1/session/:session_id/task/:task_hash/history", localhostOnly(), handler.GetTaskHistory())

	r.GET("/v1/file", localhostOnly(), handler.GetFile())
	r.GET("/v1/file/open", loopbackOnly(), sameOriginOnly(), handler.OpenFile())
	r.GET("/v1/file/locate", localhostOnly(), handler.LocateFile())
	r.GET("/v1/workdir", localhostOnly(), handler.CheckWorkDir())
	r.GET("/v1/workdir/list", localhostOnly(), handler.ListWorkDir())

	r.DELETE("/v1/key", localhostOnly(), handler.DeleteKey())
	r.GET("/v1/keys", localhostOnly(), handler.ListKeys())
	r.POST("/v1/keys", localhostOnly(), handler.SetKey())
	r.GET("/v1/voice/live", localhostOnly(), handler.VoiceLive())

	r.GET("/v1/providers", localhostOnly(), handler.ListProviders())
	r.GET("/v1/providers/quota", localhostOnly(), handler.ListProviderQuota())
	r.GET("/v1/model/quota", localhostOnly(), handler.GetModelQuota())
	r.POST("/v1/provider/:provider/key", localhostOnly(), handler.AddProviderKey())
	r.GET("/v1/provider/:provider/oauth", localhostOnly(), sameOriginOnly(), handler.ProviderOAuth())
	r.POST("/v1/provider/:provider/oauth/code", localhostOnly(), handler.SubmitProviderOAuthCode())
	r.DELETE("/v1/provider/:provider/oauth", localhostOnly(), handler.ClearProviderOAuth())
	r.GET("/v1/provider/:provider/models", localhostOnly(), handler.ListProviderModels())
	r.GET("/v1/provider/:provider/console", localhostOnly(), handler.ProviderConsole())

	r.GET("/v1/mcp", localhostOnly(), handler.ListMcpServers())
	r.GET("/v1/mcp/tools", handler.ListMCPTools())
	r.POST("/v1/mcp", localhostOnly(), handler.SetMcpServer())
	r.POST("/v1/mcp/remove", localhostOnly(), handler.RemoveMcpServer())
	r.GET("/v1/mcp/status", localhostOnly(), handler.McpStatus())
	r.GET("/v1/mcp/connectors", localhostOnly(), handler.ListMcpConnectors())
	r.POST("/v1/mcp/connector", localhostOnly(), handler.AddMcpConnector())
	r.POST("/v1/mcp/connector/remove", localhostOnly(), handler.RemoveMcpConnector())
	r.POST("/v1/mcp/reconnect", localhostOnly(), handler.McpReconnect())
	r.GET("/v1/mcp/oauth", localhostOnly(), sameOriginOnly(), handler.McpOAuthLogin())
	r.POST("/v1/mcp/oauth/callback", localhostOnly(), handler.McpOAuthCallback())
	r.POST("/v1/mcp/oauth/client", localhostOnly(), handler.McpOAuthClient())
	r.DELETE("/v1/mcp/oauth", localhostOnly(), handler.McpOAuthClear())

	r.GET("/v1/roles", localhostOnly(), handler.ListRoles())
	r.GET("/v1/role/*name", localhostOnly(), handler.GetRole())
	r.POST("/v1/role", localhostOnly(), handler.CreateRole())
	r.PATCH("/v1/role", localhostOnly(), handler.UpdateRole())
	r.DELETE("/v1/role", localhostOnly(), handler.DeleteRole())

	r.GET("/v1/tools", localhostOnly(), runtimerouteshandlertool.List())
	r.GET("/v1/tool/*name", localhostOnly(), runtimerouteshandlertool.Get())
	r.POST("/v1/tool/allow", localhostOnly(), runtimerouteshandlertool.Toggle())
	r.POST("/v1/tool/:tool_name", loopbackOnly(), jsonOnly(), runtimerouteshandlertool.Call())

	r.GET("/v1/skills", localhostOnly(), handler.ListSkills())
	r.GET("/v1/skill/*name", localhostOnly(), handler.GetSkill())
	r.DELETE("/v1/skill", localhostOnly(), handler.DeleteSkill())

	r.GET("/v1/hooks", localhostOnly(), runtimerouteshandlerhook.List())
	r.GET("/v1/hook/*name", localhostOnly(), runtimerouteshandlerhook.Get())
	r.PUT("/v1/hook", localhostOnly(), runtimerouteshandlerhook.Save())
	r.DELETE("/v1/hook", localhostOnly(), runtimerouteshandlerhook.Delete())

	r.GET("/v1/schedule", localhostOnly(), handler.ListSchedules())
	r.POST("/v1/schedule", localhostOnly(), handler.CreateSchedule())
	r.PATCH("/v1/schedule", localhostOnly(), handler.UpdateSchedule())
	r.DELETE("/v1/schedule", localhostOnly(), handler.DeleteSchedule())
	r.POST("/v1/schedule/run", localhostOnly(), handler.RunSchedule())
	r.GET("/v1/schedule/*skill", localhostOnly(), handler.GetScheduleSkill())

	r.GET("/v1/allowlist", localhostOnly(), handler.GetAllowlist())
	r.POST("/v1/allowlist", localhostOnly(), handler.SetAllowlist())

	r.GET("/v1/config/:target", localhostOnly(), handler.GetConfig())
	r.POST("/v1/config/:target", localhostOnly(), handler.SetConfig())

	r.GET("/v1/torii/error", localhostOnly(), handler.ListErrorMemory())
	r.PATCH("/v1/torii/error", localhostOnly(), handler.UpdateErrorMemory())

	r.GET("/v1/channel", localhostOnly(), handler.GetChannel())
	r.POST("/v1/channel/telegram", localhostOnly(), handler.SetTelegramChannel())
	r.POST("/v1/channel/discord", localhostOnly(), handler.SetDiscordChannel())
	r.POST("/v1/channel/line", localhostOnly(), handler.SetLineChannel())
	r.POST("/v1/channel/admin", localhostOnly(), handler.SetAdminChannel())
	r.GET("/v1/channel/:channel/chats", localhostOnly(), handler.ListChannelChats())
	r.DELETE("/v1/channel/:channel/chat", localhostOnly(), handler.DeleteChannelChat())

	r.NoRoute(localhostOnly(), func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/v1/") {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{
				"message": "not found",
				"type":    "not_found",
			}})
			return
		}
		pageIndex(c)
	})

	return r
}

func allowOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return isLocalName(parsed.Hostname())
}

func isLocalName(name string) bool {
	switch name {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return inLAN(net.ParseIP(name))
}

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Security-Policy", "script-src 'self' blob: https://cdn.jsdelivr.net; base-uri 'self'; object-src 'none'; form-action 'self'; frame-ancestors 'self'")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}

func hostOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		host := c.Request.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if !isLocalName(strings.Trim(host, "[]")) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] host: " + strconv.Quote(c.Request.Host) + " is not a local name", "type": "forbidden"}})
			return
		}
		c.Next()
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && !allowOrigin(origin) && isWriteMethod(c.Request.Method) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] origin: " + strconv.Quote(origin), "type": "forbidden"}})
			return
		}
		if origin != "" && allowOrigin(origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Private-Network", "true")
		}
		c.Header("Vary", "Origin")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func sessionNames() gin.HandlerFunc {
	return func(c *gin.Context) {
		for i, param := range c.Params {
			var err error
			switch param.Key {
			case "session_id":
				c.Params[i].Value, err = filesystem.ResolveSessionID(param.Value)
			case "task_hash":
				err = filesystem.CheckDirName(param.Key, strings.TrimSpace(param.Value))
			}
			if err != nil {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}
		c.Next()
	}
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func jsonOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.ContentType(), "application/json") {
			c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{"error": gin.H{"message": "[Invalid] Content-Type: " + strconv.Quote(c.ContentType()) + " is not application/json", "type": "unsupported_media_type"}})
			return
		}
		c.Next()
	}
}

func loopbackOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !utils.IsLoopback(c.Request.RemoteAddr) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] remote address: loopback only", "type": "forbidden"}})
			return
		}
		c.Next()
	}
}

func sameOriginOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch site := c.GetHeader("Sec-Fetch-Site"); site {
		case "", "same-origin", "none":
			c.Next()
		default:
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "[Denied] sec-fetch-site: " + strconv.Quote(site), "type": "forbidden"}})
		}
	}
}

func localhostOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := remoteIP(c)
		state := lan.Load()
		listed := state != nil && state.restricted && state.listed(ip)
		if !utils.IsLoopback(c.Request.RemoteAddr) && !inLAN(ip) && !listed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": "localhost only", "type": "forbidden"}})
			return
		}
		c.Next()
	}
}
