package agent

import (
	"encoding/json"
	"fmt"
)

// skillsContext 启用技能清单注入（无启用技能返回空串）
func (l *Loop) skillsContext() string {
	if l.Skills == nil {
		return ""
	}
	return l.Skills.Manifest()
}

// loadSkill 执行 load_skill 工具：读技能全文
func (l *Loop) loadSkill(input string) (string, error) {
	if l.Skills == nil {
		return "", fmt.Errorf("no skills mounted")
	}
	var req struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal([]byte(input), &req)
	if req.Name == "" {
		return "", fmt.Errorf("load_skill requires name")
	}
	content, err := l.Skills.Load(req.Name)
	if err != nil {
		return "[skill error] " + err.Error(), nil
	}
	return content, nil
}

