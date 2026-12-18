package mcp

import (
	"encoding/json"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

var GitHubClientSecret string

type Connector struct {
	Name         string `json:"name"`
	Label        string `json:"label"`
	Description  string `json:"description"`
	URL          string `json:"url"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"-"`
}

func Connectors() []Connector {
	var list []Connector
	if err := json.Unmarshal(configs.MCPConnectors, &list); err != nil {
		panic(msg.Wrap(msg.Internal, "json: Unmarshal", "mcp_connectors.json", err))
	}
	for i := range list {
		if list[i].Name == "github" {
			list[i].ClientSecret = GitHubClientSecret
		}
	}
	return list
}

func ConnectorByName(name string) (Connector, bool) {
	for _, c := range Connectors() {
		if c.Name == name {
			return c, true
		}
	}
	return Connector{}, false
}

func (c Connector) Server() ServerConfig {
	return ServerConfig{URL: c.URL, Auth: "oauth"}
}

func AddConnector(c Connector, clientSecret string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	if _, ok := cfg.All()[c.Name]; ok {
		return msg.New(msg.Conflict, "server", "%q already exists; remove it first to add the %s connector again", c.Name, c.Label)
	}

	cfg.Connectors[c.Name] = struct{}{}
	if err := Save(cfg); err != nil {
		return err
	}
	if err := ClearOAuth(c.Name); err != nil {
		return err
	}
	if c.ClientID == "" {
		return nil
	}
	return SaveOAuthClient(c.Name, c.ClientID, clientSecret, "")
}
