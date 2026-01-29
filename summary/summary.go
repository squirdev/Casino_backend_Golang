package summary

var (
	topic = "game_record"
)

type Worker interface {
	Execute(args []string) error
}

var (
	Dispatch = map[string]Worker{
		//"gemini": geminiWorker{},
		"pg": pgWorker{},
		"pp": ppWorker{},
	}
)
