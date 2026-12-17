package prompt

import (
	"fmt"

	"github.com/jjmrocha/joe/internal/guard"
)

const guardBlock = `
<guard>
Every tool call you make is screened against the file, remote-state and secret
rules in <boundaries> before it runs. A call that breaks them is refused with
%q. The refusal does not say which rule the call broke.

When a call is refused, do not try the same change through another tool.
Stop, tell the user what was refused and which rule you think it broke, and
let them decide.

A call refused with %q was too large to screen. Make the same change in
smaller calls.
</guard>
`

func buildGuard() string {
	return fmt.Sprintf(guardBlock, guard.ErrToolCallRejected.Error(), guard.ErrToolCallTooLarge.Error())
}
