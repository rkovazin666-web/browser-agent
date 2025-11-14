package llm

type DecisionRequest struct {
	Goal    string `json:"goal"`
	DOM     string `json:"dom"`
	History string `json:"history"`
}

type DecisionResponse struct {
	Action string `json:"action"`           // navigate  click  input  click-and-wait  done
	Target string `json:"target,omitempty"` // css-path или любой идентификатор
	Value  string `json:"value,omitempty"`  // текст для input
}

type LLMAction struct {
	Action string `json:"action"`           // navigate | click | input | click-and-wait | note | done
	Target string `json:"target,omitempty"` // css_path или другой идентификатор
	Value  string `json:"value,omitempty"`  // текст для input или содержимое note
}
