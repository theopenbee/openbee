package i18n

import "github.com/theopenbee/openbee/internal/uiblock"

// Messages holds all user-visible text, keyed by YAML tags.
type Messages struct {
	Runtime RuntimeMessages `yaml:"runtime"`
}

// RuntimeMessages holds server-runtime user-visible text (sent to IM users,
// platform placeholders, etc.) that must respond to the language setting.
type RuntimeMessages struct {
	FailureNotifier FailureNotifierMessages `yaml:"failure_notifier"`
	RPC             RPCRuntimeMessages      `yaml:"rpc"`
	EngineCommand   EngineCommandMessages   `yaml:"engine_command"`
	ClearCommand    ClearCommandMessages    `yaml:"clear_command"`
	StopCommand     StopCommandMessages     `yaml:"stop_command"`
	StatusCommand   StatusCommandMessages   `yaml:"status_command"`
	ListCommand     ListCommandMessages     `yaml:"list_command"`
	CancelCommand   CancelCommandMessages   `yaml:"cancel_command"`
	UnknownCommand  UnknownCommandMessages  `yaml:"unknown_command"`
	UIBlock         UIBlockMessages         `yaml:"ui_block"`
}

// EngineCommandMessages holds text sent to IM users by the /engine command handler.
type EngineCommandMessages struct {
	Usage           string `yaml:"usage"`
	SwitchFailed    string `yaml:"switch_failed"`
	DefaultSwitched string `yaml:"default_switched"` // contains %s (engine name)
	WorkerNotFound  string `yaml:"worker_not_found"` // contains %s (worker name)
	WorkerSwitched  string `yaml:"worker_switched"`  // contains %s, %s (worker, engine)
	UnknownEngine   string `yaml:"unknown_engine"`   // contains %s, %s (engine, supported list)
	BusyMessages    string `yaml:"busy_messages"`
	BusyExecutions  string `yaml:"busy_executions"`
	BusyTasks       string `yaml:"busy_tasks"`
	Current         string `yaml:"current"` // contains %s (engine name)
}

// ClearCommandMessages holds text sent to IM users by the /clear command handler.
type ClearCommandMessages struct {
	Usage                  string `yaml:"usage"`
	WorkerNotFound         string `yaml:"worker_not_found"` // contains %s (worker name)
	WorkerDuplicate        string `yaml:"worker_duplicate"` // contains %s, %s (name, id list)
	NoContext              string `yaml:"no_context"`
	LookupFailed           string `yaml:"lookup_failed"`
	ConfirmHeader          string `yaml:"confirm_header"`
	ConfirmAgentLine       string `yaml:"confirm_agent_line"`   // contains %s, %s (name, engine)
	ConfirmTasksHeader     string `yaml:"confirm_tasks_header"` // contains %d (task count)
	ConfirmFooter          string `yaml:"confirm_footer"`
	Cleared                string `yaml:"cleared"`                   // contains %s (agent/engine list)
	ClearedWithTasks       string `yaml:"cleared_with_tasks"`        // contains %s, %d (list, cancelled count)
	WorkerCleared          string `yaml:"worker_cleared"`            // contains %s, %s (worker name, engine)
	WorkerClearedWithTasks string `yaml:"worker_cleared_with_tasks"` // contains %s, %s, %d (name, engine, cancelled count)
	WorkerConfirmHeader    string `yaml:"worker_confirm_header"`     // contains %s, %s (name, engine)
	WorkerConfirmFooter    string `yaml:"worker_confirm_footer"`     // contains %s (name)
	ConfirmButton          string `yaml:"confirm_button"`
	CancelButton           string `yaml:"cancel_button"`
	Cancelled              string `yaml:"cancelled"`
}

// StopCommandMessages holds text sent to IM users by the /stop command handler.
type StopCommandMessages struct {
	Usage               string `yaml:"usage"`
	Stopped             string `yaml:"stopped"`
	StoppedWithMessages string `yaml:"stopped_with_messages"`
	CancelledMessages   string `yaml:"cancelled_messages"`
	NothingToStop       string `yaml:"nothing_to_stop"`
	LookupFailed        string `yaml:"lookup_failed"`
	WorkerNotFound      string `yaml:"worker_not_found"`       // contains %q (worker name)
	WorkerDuplicate     string `yaml:"worker_duplicate"`       // contains %q, %s (name, id list)
	WorkerStopped       string `yaml:"worker_stopped"`         // contains %s, %d (worker name, cancelled count)
	WorkerNothingToStop string `yaml:"worker_nothing_to_stop"` // contains %s (worker name)
	WorkerStopFailed    string `yaml:"worker_stop_failed"`     // contains %s (worker name)
}

// StatusCommandMessages holds text sent to IM users by the /status command handler.
type StatusCommandMessages struct {
	Usage        string `yaml:"usage"`
	LookupFailed string `yaml:"lookup_failed"`
	Header       string `yaml:"header"`
	SectionBees  string `yaml:"section_bees"`
	SectionTasks string `yaml:"section_tasks"`
	EmptyMarker  string `yaml:"empty_marker"`
	BeeLine      string `yaml:"bee_line"`
	TaskLine     string `yaml:"task_line"`
	StopButton   string `yaml:"stop_button"` // contains %s (worker name)
}

// ListCommandMessages holds text sent to IM users by the /list command handler.
type ListCommandMessages struct {
	Usage         string `yaml:"usage"`
	LookupFailed  string `yaml:"lookup_failed"`
	HeaderAll     string `yaml:"header_all"`
	HeaderSearch  string `yaml:"header_search"`
	EmptyAll      string `yaml:"empty_all"`
	EmptySearch   string `yaml:"empty_search"`
	Line          string `yaml:"line"`
	StatusIdle    string `yaml:"status_idle"`
	StatusWorking string `yaml:"status_working"`
	StatusError   string `yaml:"status_error"`
}

type CancelCommandMessages struct {
	Usage            string `yaml:"usage"`
	LookupFailed     string `yaml:"lookup_failed"`
	Empty            string `yaml:"empty"`
	Header           string `yaml:"header"` // contains %d (task count)
	Line             string `yaml:"line"`   // contains %d, %s, %s, %s, %s (number, worker, instruction, when, task id)
	Footer           string `yaml:"footer"`
	Button           string `yaml:"button"`         // contains %d (number)
	ScheduledWhen    string `yaml:"scheduled_when"` // contains %s, %s (cron, next run)
	NotFound         string `yaml:"not_found"`      // contains %s (task id)
	CancelFailed     string `yaml:"cancel_failed"`
	Cancelled        string `yaml:"cancelled"`         // contains %s, %s (worker, instruction)
	CountdownCreated string `yaml:"countdown_created"` // contains %s, %s, %s (worker, instruction, run time)
	ScheduledCreated string `yaml:"scheduled_created"` // contains %s, %s, %s, %s (worker, instruction, cron, next run)
	CreatedFooter    string `yaml:"created_footer"`    // contains %s (task id)
	CancelButton     string `yaml:"cancel_button"`
}

type UIBlockMessages struct {
	Reply      string `yaml:"reply"`
	Yes        string `yaml:"yes"`
	No         string `yaml:"no"`
	Chart      string `yaml:"chart"`
	Steps      string `yaml:"steps"`
	Cards      string `yaml:"cards"`
	Swatches   string `yaml:"swatches"`
	Metrics    string `yaml:"metrics"`
	Checklist  string `yaml:"checklist"`
	Form       string `yaml:"form"`
	Required   string `yaml:"required"`
	OutOfRange string `yaml:"out_of_range"`
	NotNumber  string `yaml:"not_number"`
	NotOption  string `yaml:"not_option"`
	TooLong    string `yaml:"too_long"`
}

func (m UIBlockMessages) Labels() uiblock.Labels {
	return uiblock.Labels{
		Reply: m.Reply, Yes: m.Yes, No: m.No,
		Chart: m.Chart, Steps: m.Steps, Cards: m.Cards, Swatches: m.Swatches,
		Metrics: m.Metrics, Checklist: m.Checklist, Form: m.Form,
		Required: m.Required, OutOfRange: m.OutOfRange, NotNumber: m.NotNumber, NotOption: m.NotOption, TooLong: m.TooLong,
	}
}

type UnknownCommandMessages struct {
	Unknown    string `yaml:"unknown"`
	Suggestion string `yaml:"suggestion"`
	Available  string `yaml:"available"`
}

// FailureNotifierMessages holds text sent to IM users when a task fails.
type FailureNotifierMessages struct {
	TaskFailed    string `yaml:"task_failed"`    // prefix e.g. "❌ Task execution failed"
	TaskCancelled string `yaml:"task_cancelled"` // prefix for cancellation notifications
	ParseFailed   string `yaml:"parse_failed"`   // worker-line when message parse failed; contains leading \n
	WorkerLine    string `yaml:"worker_line"`    // worker-line template when worker name is known; contains leading \n and %s
	Failed        string `yaml:"failed"`         // error suffix template; contains %s
}

// RPCRuntimeMessages holds RPC tool runtime text sent back to the bee agent.
type RPCRuntimeMessages struct {
	ClearSessionConfirm      string `yaml:"clear_session_confirm"`       // confirmation prompt; contains %d (worker count)
	ClearSessionTasksConfirm string `yaml:"clear_session_tasks_confirm"` // task confirmation prompt; contains %d (task count)
}
