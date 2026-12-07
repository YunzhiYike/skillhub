package contract

// AIConfig contains only public connection metadata. API keys stay on the device.
type AIConfig struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	HasKey   bool   `json:"hasKey"`
}

type AIOptimizationRequest struct {
	Provider    string `json:"provider"`
	FilePath    string `json:"filePath"`
	Scope       string `json:"scope"`
	Content     string `json:"content"`
	Instruction string `json:"instruction"`
}

type AIOptimizationResult struct {
	TaskID   string `json:"taskId"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Original string `json:"original"`
	Content  string `json:"content"`
}

type AIOptimizationState struct {
	Task   Task                  `json:"task"`
	Result *AIOptimizationResult `json:"result,omitempty"`
}
