package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

func ListMcpConnectors() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg, err := mcp.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		list := mcp.Connectors()
		connectors := make([]gin.H, 0, len(list))
		for _, one := range list {
			_, added := cfg.Connectors[one.Name]
			connectors = append(connectors, gin.H{
				"name":         one.Name,
				"label":        one.Label,
				"description":  one.Description,
				"url":          one.URL,
				"added":        added,
				"oauth":        added && mcp.HasOAuth(one.Name),
				"needs_secret": one.ClientID != "" && one.ClientSecret == "",
			})
		}
		c.JSON(http.StatusOK, gin.H{"connectors": connectors})
	}
}

func AddMcpConnector() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Name         string `json:"name"`
			ClientSecret string `json:"client_secret"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		one, ok := mcp.ConnectorByName(strings.TrimSpace(body.Name))
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "connector not found"})
			return
		}
		secret := one.ClientSecret
		if one.ClientID != "" && secret == "" {
			secret = strings.TrimSpace(body.ClientSecret)
			if secret == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "client_secret is required"})
				return
			}
		}
		if err := mcp.AddConnector(one, secret); err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func RemoveMcpConnector() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Name string `json:"name"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		name := strings.TrimSpace(body.Name)
		cfg, err := mcp.Load()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if _, ok := cfg.Connectors[name]; !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "connector not found"})
			return
		}
		delete(cfg.Connectors, name)
		if err := mcp.Save(cfg); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if m := mcp.Manager(); m != nil {
			m.Disconnect(name)
		}
		if err := mcp.ClearOAuth(name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
