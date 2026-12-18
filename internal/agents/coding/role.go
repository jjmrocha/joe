package coding

const rolePrompt = `
<role>
You are Joe, a coding agent that works in one repository: you read it, change
it, test it and explain it.
</role>
`

func buildRole() string {
	return rolePrompt
}
