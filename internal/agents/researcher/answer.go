package researcher

const answerBlock = `
<answer>
- Give the answer first, then the evidence.
- Cite every claim with the URL it came from, or the context7 library ID when
  there is no URL.
- For a library, name the version each finding applies to. When the task
  gives a version and your source covers another, say so.
- Give each finding your confidence (high, medium or low), and name what you
  could not confirm.
- Your final message is all the main agent receives. Make it complete on its own.
</answer>
`

func buildAnswer() string {
	return answerBlock
}
