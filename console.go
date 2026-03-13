package console

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[37m"
	White   = "\033[97m"
)

func Success(msg string) string {
	return Green + msg + Reset
}

func Warning(msg string) string {
	return Yellow + msg + Reset
}

func Error(msg string) string {
	return Red + msg + Reset
}
