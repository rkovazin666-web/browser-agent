package agent

import (
	"browser-agent/internal/browser"
	"browser-agent/internal/llm"
	"log"
)

type Agent struct {
	br      *browser.Browser
	llm     *llm.Client
	history []string
	goal    string

	report []string
}

func (a *Agent) SetGoal(goal string) {
	a.goal = goal
}

func New(br *browser.Browser, llmClient *llm.Client) *Agent {
	return &Agent{
		br:      br,
		llm:     llmClient,
		history: []string{},
		goal:    "Выполняй задачу, которую даст пользователь", // можно менять снаружи
	}
}
func (a *Agent) AddReportLine(line string) {
	if line == "" {
		return
	}
	a.report = append(a.report, line)
}

func (a *Agent) PrintReport() {
	if len(a.report) == 0 {
		log.Println("Отчёт пуст (LLM не прислал note-действий).")
		return
	}
	log.Println("===== ОТЧЁТ АГЕНТА =====")
	for _, line := range a.report {
		log.Println(line)
	}
	log.Println("========================")
}

func (a *Agent) HistoryString() string {
	out := ""
	for _, h := range a.history {
		out += h + "\n"
	}
	return out
}
