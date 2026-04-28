package endpoints

const BasePath = "/api/v1"

const (
	ListTemplates  = BasePath + "/templates"
	CreateTemplate = BasePath + "/templates"
	GetTemplate    = BasePath + "/templates/%s"
	UpdateTemplate = BasePath + "/templates/%s"
	DeleteTemplate = BasePath + "/templates/%s"
	GetBySlug      = BasePath + "/templates/by-slug/%s"
)

const (
	RenderSync      = BasePath + "/render"
	RenderAsync     = BasePath + "/render/async"
	RenderBatch     = BasePath + "/render/batch"
	GetRenderJob    = BasePath + "/render/jobs/%s"
	ListRenderJobs  = BasePath + "/render/jobs"
)

const (
	GetImage     = BasePath + "/images/%s"
	ListImages   = BasePath + "/images"
	ServeImage   = BasePath + "/images/%s/file"
)

const (
	GetSettings    = BasePath + "/settings/%s"
	UpdateSettings = BasePath + "/settings/%s"
	GetStats       = BasePath + "/stats"
)
