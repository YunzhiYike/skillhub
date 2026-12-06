// Package contract defines the versioned data exchanged by desktop and cloud.
package contract

type File struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}

type Skill struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Version       string   `json:"version"`
	Tags          []string `json:"tags"`
	Channels      []string `json:"channels"`
	Files         []File   `json:"files"`
	Favorite      bool     `json:"favorite"`
	Source        string   `json:"source"`
	UpstreamID    string   `json:"upstreamId,omitempty"`
	UpstreamHash  string   `json:"upstreamHash,omitempty"`
	Author        string   `json:"author"`
	UpdatedAt     string   `json:"updatedAt"`
	LastUsedAt    string   `json:"lastUsedAt,omitempty"`
	SyncStatus    string   `json:"syncStatus"`
	CloudRevision int64    `json:"cloudRevision"`
	Hash          string   `json:"hash"`
	ChangeNote    string   `json:"changeNote"`
	Downloads     int      `json:"downloads"`
	Subscribed    bool     `json:"subscribed"`
}

type Installation struct {
	ActivationStatus string `json:"activationStatus,omitempty"`
	StartupFile      string `json:"startupFile,omitempty"`
	StartupKey       string `json:"startupKey,omitempty"`
	StartupHash      string `json:"startupHash,omitempty"`
	StartupError     string `json:"startupError,omitempty"`
	ID               string `json:"id"`
	SkillID          string `json:"skillId"`
	Name             string `json:"name"`
	Version          string `json:"version"`
	ProjectID        string `json:"projectId"`
	ChannelID        string `json:"channelId"`
	Scope            string `json:"scope"`
	Path             string `json:"path"`
	Hash             string `json:"hash"`
	BaseDir          string `json:"baseDir"`
	RelativePath     string `json:"relativePath"`
	BackupPath       string `json:"backupPath"`
	UpdatedAt        string `json:"updatedAt"`
}

type Project struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Channels  []string `json:"channels"`
	UpdatedAt string   `json:"updatedAt"`
}

type Channel struct {
	AutoLoadMode string `json:"autoLoadMode"`
	StartupFile  string `json:"startupFile"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Path         string `json:"path"`
	ProjectDir   string `json:"projectDir"`
	Status       string `json:"status"`
	Capability   string `json:"capability"`
	Version      string `json:"version"`
}

type Notification struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	ResourceID string `json:"resourceId"`
	Read       bool   `json:"read"`
	CreatedAt  string `json:"createdAt"`
}

type TaskItem struct {
	Label  string `json:"label"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type Task struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	Progress  int        `json:"progress"`
	Items     []TaskItem `json:"items"`
	Error     string     `json:"error"`
	CreatedAt string     `json:"createdAt"`
	UpdatedAt string     `json:"updatedAt"`
}

type Publication struct {
	ID          string `json:"id"`
	SkillID     string `json:"skillId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	Reason      string `json:"reason"`
	Author      string `json:"author"`
	CreatedAt   string `json:"createdAt"`
	ReviewedAt  string `json:"reviewedAt"`
	Skill       *Skill `json:"skill,omitempty"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type Auth struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type Settings struct {
	Theme      string `json:"theme"`
	AutoSync   bool   `json:"autoSync"`
	CloudURL   string `json:"cloudUrl"`
	DeviceName string `json:"deviceName"`
}

type Snapshot struct {
	Categories     []string       `json:"categories"`
	Skills         []Skill        `json:"skills"`
	Projects       []Project      `json:"projects"`
	Channels       []Channel      `json:"channels"`
	Installations  []Installation `json:"installations"`
	Tasks          []Task         `json:"tasks"`
	Notifications  []Notification `json:"notifications"`
	Publications   []Publication  `json:"publications"`
	Settings       Settings       `json:"settings"`
	User           *User          `json:"user"`
	DataDir        string         `json:"dataDir"`
	CloudConnected bool           `json:"cloudConnected"`
	LastSync       string         `json:"lastSync"`
}

type ApplyRequest struct {
	SkillIDs   []string `json:"skillIds"`
	ProjectIDs []string `json:"projectIds"`
	ChannelIDs []string `json:"channelIds"`
	Scope      string   `json:"scope"`
	Overwrite  bool     `json:"overwrite"`
}

type ApplyTarget struct {
	StartupFile string `json:"startupFile,omitempty"`
	StartupNote string `json:"startupNote,omitempty"`
	SkillID     string `json:"skillId"`
	SkillName   string `json:"skillName"`
	ProjectID   string `json:"projectId"`
	ChannelID   string `json:"channelId"`
	Scope       string `json:"scope"`
	Path        string `json:"path"`
	Status      string `json:"status"`
	Reason      string `json:"reason"`
}

type SyncRecord struct {
	Skill     Skill  `json:"skill"`
	Revision  int64  `json:"revision"`
	UpdatedAt string `json:"updatedAt"`
}

type SyncPush struct {
	Skill            Skill `json:"skill"`
	ExpectedRevision int64 `json:"expectedRevision"`
}

type Conflict struct {
	ID     string     `json:"id"`
	Local  Skill      `json:"local"`
	Remote SyncRecord `json:"remote"`
}

type Event struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	ResourceID string `json:"resourceId"`
	CreatedAt  string `json:"createdAt"`
}
