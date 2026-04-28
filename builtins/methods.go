package builtins

import (
	methods "git-acm.vlaanderen.be/libs/gonja/v2/builtins/methods"
	"git-acm.vlaanderen.be/libs/gonja/v2/exec"
)

// Methods exports all builtins methods.
var Methods exec.Methods = methods.All
