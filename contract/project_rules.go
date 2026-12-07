package contract

type ProjectLanguage struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

type ProjectEvidence struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	Content   string `json:"content"`
	Truncated bool   `json:"truncated"`
	Redacted  bool   `json:"redacted"`
}

type ProjectFramework struct {
	Name     string `json:"name"`
	Evidence string `json:"evidence"`
}

type ProjectCommand struct {
	Directory string `json:"directory"`
	Command   string `json:"command"`
	Evidence  string `json:"evidence"`
}

type ProjectScan struct {
	ID           string             `json:"id"`
	ProjectID    string             `json:"projectId"`
	ProjectName  string             `json:"projectName"`
	CreatedAt    string             `json:"createdAt"`
	FilesVisited int                `json:"filesVisited"`
	Skipped      int                `json:"skipped"`
	Limited      bool               `json:"limited"`
	Languages    []ProjectLanguage  `json:"languages"`
	Frameworks   []ProjectFramework `json:"frameworks"`
	Commands     []ProjectCommand   `json:"commands"`
	Paths        []string           `json:"paths"`
	Files        []ProjectEvidence  `json:"files"`
	Notes        []string           `json:"notes"`
}

type ProjectScanState struct {
	Task Task         `json:"task"`
	Scan *ProjectScan `json:"scan,omitempty"`
}

type ProjectRulesRequest struct {
	ScanID      string   `json:"scanId"`
	Provider    string   `json:"provider"`
	Paths       []string `json:"paths"`
	Instruction string   `json:"instruction"`
}

type ProjectRulesResult struct {
	RetrievalBytes   int                `json:"retrievalBytes"`
	ModelRounds      int                `json:"modelRounds"`
	PromptTokens     int                `json:"promptTokens"`
	CompletionTokens int                `json:"completionTokens"`
	ToolTrace        []ProjectToolTrace `json:"toolTrace"`
	TaskID           string             `json:"taskId"`
	ProjectID        string             `json:"projectId"`
	ProjectName      string             `json:"projectName"`
	ScanID           string             `json:"scanId"`
	Provider         string             `json:"provider"`
	Model            string             `json:"model"`
	Content          string             `json:"content"`
	Sources          []string           `json:"sources"`
}

type ProjectToolTrace struct {
	Tool      string `json:"tool"`
	Arguments string `json:"arguments"`
	Bytes     int    `json:"bytes"`
	Error     bool   `json:"error"`
}

type ProjectRulesState struct {
	Task   Task                `json:"task"`
	Result *ProjectRulesResult `json:"result,omitempty"`
}
