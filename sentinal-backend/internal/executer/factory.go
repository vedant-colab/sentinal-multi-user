package executor

func GetExecutor(lang string) Executor {
	switch lang {
	case "python":
		return PythonExecutor{}
	case "javascript":
		return JSExecutor{}
	case "go":
		return GoExecutor{}
	default:
		return nil
	}
}
