package command

func RunUncheck(args []string) {
	runToggleBase(args, func(t *Todo) { t.Done = false })
}
