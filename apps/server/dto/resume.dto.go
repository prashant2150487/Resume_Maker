package dto

type CreateResumeRequest struct {
	Title        string           `json:"title" binding:"required"`
	PersonalInfo map[string]any   `json:"personal_info"`
	Skills       []string         `json:"skills"`
	Experience   []map[string]any `json:"experience"`
	Education    []map[string]any `json:"education"`
	Projects     []map[string]any `json:"projects"`
}

type UpdateResumeRequest struct {
	Title        string           `json:"title" binding:"required"`
	PersonalInfo map[string]any   `json:"personal_info"`
	Skills       []string         `json:"skills"`
	Experience   []map[string]any `json:"experience"`
	Education    []map[string]any `json:"education"`
	Projects     []map[string]any `json:"projects"`
}
