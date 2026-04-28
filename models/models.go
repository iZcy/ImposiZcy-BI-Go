package models

import "time"

type OutputFormat string

const (
	OutputFormatPNG OutputFormat = "png"
	OutputFormatJPEG OutputFormat = "jpeg"
	OutputFormatWEBP OutputFormat = "webp"
)

type PrintTemplate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	HTML        string    `json:"html,omitempty"`
	CSS         string    `json:"css,omitempty"`
	DataSchema  string    `json:"data_schema"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Tags        []Tag     `json:"tags,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type RenderJob struct {
	ID           string      `json:"id"`
	TemplateID   string      `json:"template_id"`
	Data         interface{} `json:"data"`
	OutputFormat OutputFormat `json:"output_format"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	Status       string      `json:"status"`
	ImageURL     string      `json:"image_url,omitempty"`
	Error        string      `json:"error,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	CompletedAt  *time.Time  `json:"completed_at,omitempty"`
}

type ImageOutput struct {
	ID         string    `json:"id"`
	RenderJobID string   `json:"render_job_id"`
	TemplateID string    `json:"template_id"`
	Format     string    `json:"format"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	FileSize   int64     `json:"file_size"`
	FilePath   string    `json:"file_path"`
	CreatedAt  time.Time `json:"created_at"`
}
