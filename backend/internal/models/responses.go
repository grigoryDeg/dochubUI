package models

// SuccessResponseWithSuccesOnly структура успешного ответа с одним полем 'success'
type SuccessResponseWithSuccesOnly struct {
	Success bool `json:"success" example:"true"`
}

// SuccessResponseWithDataOnly структура успешного ответа с одним полем 'data'
type SuccessResponseWithDataOnly struct {
	Data interface{} `json:"data,omitempty"`
}

// SuccessResponse структура успешного ответа
type SuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse структура ответа с ошибкой
type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Error   string `json:"error" example:"Not Found"`
	Message string `json:"message,omitempty"`
}

// ComponentResponse структура ответа при получении компонента
type ComponentResponse struct {
	Success   bool `json:"success" example:"true"`
	Component struct {
		Path  string      `json:"path" example:"some.component.path"`
		Data  interface{} `json:"data"`
		Found bool        `json:"found" example:"true"`
	} `json:"component"`
}

// AddComponentResponse структура ответа с добавлении компонента
type AddComponentResponse struct {
	Success   bool `json:"success" example:"true"`
	Component struct {
		Path string `json:"path" example:"some.component.path"`
	} `json:"component"`
}

// UpdateComponentResponse структура ответа с обновлением компонента
type UpdateComponentResponse struct {
	Success   bool `json:"success" example:"true"`
	Component struct {
		Path string      `json:"path" example:"some.component.path"`
		Data interface{} `json:"data"`
	} `json:"component"`
}

// DeleteComponentResponse структура успешного ответа при удалении компонента
type DeleteComponentResponse struct {
	Success   bool `json:"success" example:"false"`
	Component struct {
		Found bool `json:"found" example:"true"`
	} `json:"component"`
}

// FileStatusResponse структура ответа со статусами файлов
type FileStatusResponse struct {
	Success          bool `json:"success" example:"true"`
	ComponentsStatus bool `json:"componentsStatus" example:"true"`
	ContextsStatus   bool `json:"contextsStatus" example:"true"`
}

// TreeResponse структура ответа с деревом
type TreeResponse struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data"`
}
