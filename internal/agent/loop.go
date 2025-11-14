package agent

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"browser-agent/internal/dom"
	"browser-agent/internal/llm"
)

// одна итерация цикла агента
func (a *Agent) loopOnce() (bool, error) {
	log.Println("loopOnce: start") // <-- лог, чтобы видеть, что цикл вообще крутится

	// 1. Снять текущий HTML из браузера
	html, err := a.br.ExtractDOM()
	if err != nil {
		log.Println("loopOnce: extract DOM error:", err)
		return false, fmt.Errorf("extract DOM: %w", err)
	}

	// 2. Упростить DOM до списка элементов
	nodes, err := dom.Reduce(html)
	if err != nil {
		log.Println("loopOnce: reduce DOM error:", err)
		return false, fmt.Errorf("reduce DOM: %w", err)
	}

	jsonDOM, err := json.Marshal(nodes)
	if err != nil {
		log.Println("loopOnce: marshal DOM error:", err)
		return false, fmt.Errorf("marshal DOM: %w", err)
	}

	// 3. Попросить принять решение
	raw, err := a.llm.Decide(a.goal, string(jsonDOM), a.HistoryString())
	if err != nil {
		log.Println("loopOnce: llm decide error:", err)
		return false, fmt.Errorf("llm decide: %w", err)
	}

	raw = strings.TrimSpace(raw)
	raw = strings.Trim(raw, "`")

	log.Println("LLM RAW:", raw)

	// 3.1. Вытаскиваем ровно JSON-объект { ... }
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end <= start {
		log.Println("LLM response without JSON object:", raw)
		return false, nil
	}
	rawJSON := raw[start : end+1]

	// 4. Парсим JSON в структуру действия
	var act llm.LLMAction
	if err := json.Unmarshal([]byte(rawJSON), &act); err != nil {
		log.Println("LLM invalid JSON:", raw)
		return false, nil
	}

	// 4.1. Нормализуем action
	act.Action = strings.ToLower(strings.TrimSpace(act.Action))

	switch act.Action {
	case "open_url", "open-url", "goto", "go_to", "go":
		act.Action = "navigate"
	}

	a.history = append(a.history,
		fmt.Sprintf("LLM: action=%s target=%s value=%s", act.Action, act.Target, act.Value),
	)
	log.Println("LLM parsed:", act.Action, act.Target, act.Value)

	// 5. Специальные случаи

	if act.Action == "note" {
		if v := strings.TrimSpace(act.Value); v != "" {
			a.report = append(a.report, v)
			log.Println("NOTE:", v)
		}
		return false, nil
	}

	if act.Action == "done" {
		if v := strings.TrimSpace(act.Value); v != "" {
			a.report = append(a.report, v)
			log.Println("DONE with note:", v)
		} else {
			log.Println("DONE")
		}
		return true, nil
	}

	// 6. Остальные действия — через браузер
	if err := a.br.Do(act.Action, act.Target, act.Value); err != nil {
		log.Println("browser error:", err)
		a.history = append(a.history, "browser error: "+err.Error())
		return false, nil
	}

	log.Println("browser action executed:", act.Action, act.Target, act.Value)

	time.Sleep(2 * time.Second)

	return false, nil
}

// Основной цикл агента
func (a *Agent) Run() error {
	for {
		done, err := a.loopOnce()
		if err != nil {
			return err
		}
		if done {
			log.Println("Агент завершил задачу")
			a.PrintReport()
			return nil
		}
	}
}
