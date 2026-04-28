package builtins

import "git-acm.vlaanderen.be/libs/gonja/v2/exec"

var GlobalVariables = exec.NewContext(map[string]any{
	"gonja": map[string]any{
		"version": "v0.0.0+trunk",
	},
})
