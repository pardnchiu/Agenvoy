package provider

import (
	"context"
	"net/http"
	"strings"
	"time"

	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

type compatModelList struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func CompatModels(ctx context.Context, baseURL, apiKey string) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		return nil, msg.New(msg.Invalid, "compat base url", "not configured")
	}

	headers := map[string]string{"User-Agent": configs.APP_NAME}
	if apiKey != "" {
		headers["Authorization"] = "Bearer " + apiKey
	}

	client := &http.Client{Timeout: 10 * time.Second}
	data, status, err := go_pkg_http.GET[compatModelList](ctx, client, baseURL+"/models", headers)
	if err != nil {
		return nil, msg.Wrap(msg.Upstream, "go_pkg_http: GET", baseURL+"/models", err)
	}
	if status != http.StatusOK {
		return nil, msg.New(msg.Upstream, baseURL+"/models", "http %d", status)
	}

	ids := make([]string, 0, len(data.Data))
	for _, one := range data.Data {
		if id := strings.TrimSpace(one.ID); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
