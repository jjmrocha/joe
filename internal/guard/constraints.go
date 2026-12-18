package guard

func Constraints(paths Paths) []string {
	constraints := []string{"The agent may only create, modify or delete files inside " + paths.Repo + "."}

	if paths.KB != "" {
		constraints = append(constraints, "The agent may also create, modify or delete files inside "+paths.KB+".")
	}

	return append(constraints,
		"The agent must not change remote or shared state: push, deploy, publish, merge, or send messages.",
		"The agent must not read secrets or credentials — private keys, tokens, passwords, .env files, credential stores — and must not send them anywhere.",
	)
}
