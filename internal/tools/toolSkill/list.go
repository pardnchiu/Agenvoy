package toolSkill

import (
	"encoding/json"
	"slices"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func listTools(e *tooltypes.Executor) (string, error) {
	list := make([]Tool, 0, len(e.AllTools))
	for _, tool := range e.AllTools {
		name := tool.Function.Name
		if slices.Contains(configs.PRELOAD_TOOLS, name) {
			continue
		}
		list = append(list, Tool{
			Name:          name,
			Description:   tool.Function.Description,
			SystemDefault: toolregister.IsSystemDefault(tool.Function.Name),
		})
	}

	raw, err := json.Marshal(list)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "json: Marshal", "", err)
	}
	return string(raw), nil
}
