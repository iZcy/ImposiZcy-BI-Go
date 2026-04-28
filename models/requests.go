package models

type CreateTemplateRequest struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	HTML       string `json:"html"`
	CSS        string `json:"css,omitempty"`
	DataSchema string `json:"data_schema"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Tags       []Tag  `json:"tags,omitempty"`
}

type UpdateTemplateRequest struct {
	Name       *string `json:"name,omitempty"`
	HTML       *string `json:"html,omitempty"`
	CSS        *string `json:"css,omitempty"`
	DataSchema *string `json:"data_schema,omitempty"`
	Width      *int    `json:"width,omitempty"`
	Height     *int    `json:"height,omitempty"`
	Tags       []Tag   `json:"tags,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

type RenderRequest struct {
	TemplateSlug string      `json:"template_slug"`
	Data         interface{} `json:"data"`
	OutputFormat string      `json:"output_format,omitempty"`
	Width        *int        `json:"width,omitempty"`
	Height       *int        `json:"height,omitempty"`
	Async        bool        `json:"async,omitempty"`
}

type BatchRenderRequest struct {
	Items []RenderRequest `json:"items" validate:"required,dive"`
}
