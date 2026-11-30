package dockerutil

import (
	"encoding/json"

	"github.com/moby/moby/api/types/container"
)

// ExtractContainers extracts containers efficiently without JSON round-trip when possible
func ExtractContainers(res interface{}) []map[string]interface{} {
	if summaries, ok := res.([]container.Summary); ok {
		ret := make([]map[string]interface{}, len(summaries))
		for i, s := range summaries {
			names := make([]interface{}, len(s.Names))
			for j, n := range s.Names {
				names[j] = n
			}
			ret[i] = map[string]interface{}{
				"ID":      s.ID,
				"Id":      s.ID,
				"Names":   names,
				"Image":   s.Image,
				"State":   s.State,
				"Status":  s.Status,
				"Created": s.Created,
			}
		}
		return ret
	}

	b, _ := json.Marshal(res)
	var m interface{}
	json.Unmarshal(b, &m)

	if list, ok := m.([]interface{}); ok {
		var ret []map[string]interface{}
		for _, item := range list {
			if mm, ok := item.(map[string]interface{}); ok {
				ret = append(ret, mm)
			}
		}
		return ret
	}
	if mm, ok := m.(map[string]interface{}); ok {
		for _, val := range mm {
			if list, ok := val.([]interface{}); ok {
				var ret []map[string]interface{}
				for _, item := range list {
					if mmm, ok := item.(map[string]interface{}); ok {
						ret = append(ret, mmm)
					}
				}
				return ret
			}
		}
	}
	return nil
}
