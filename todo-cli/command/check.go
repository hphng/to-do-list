package command

func RunCheck(args []string) {
	runToggleBase(args, func(t *Todo) { t.Done = true })
}
