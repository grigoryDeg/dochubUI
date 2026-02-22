package models

// GetComponentRequest запрос для получения компонента
type GetComponentRequest struct {
	Path string `json:"path" example:"some.component.path"`
}

// DeleteComponentRequest запрос для удаления компонента
type DeleteComponentRequest struct {
	Path string `json:"path" example:"some.component.path"`
}

// AddComponentRequest запрос для добавления компонента
type AddComponentRequest struct {
	Path string `json:"path" example:"new.component.path"`
}

// UpdateComponentRequest запрос для обновления компонента
type UpdateComponentRequest struct {
	Path string `json:"path" example:"existing.component.path"`
	Yaml string `json:"yaml" example:"name: Component\ndescription: New component"`
}
