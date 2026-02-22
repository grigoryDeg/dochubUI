package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"profile/internal/service"
	"regexp"
	"strings"

	"github.com/goccy/go-yaml"

	_ "profile/internal/models"
)

// HandleUploadYaml godoc
// @Summary Загрузить components.yaml файл
// @Description Загружает YAML файл с компонентами (components.yaml) в систему
// @Tags YAML
// @Accept multipart/form-data
// @Produce json
// @Param yaml_file formData file true "YAML файл с компонентами"
// @Success 200 {object} models.SuccessResponseWithSuccesOnly "Успешная загрузка"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/uploadTreeYaml [post]
func HandleUploadYaml(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, "failed to parse form", http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("yaml_file")
		if err != nil {
			http.Error(w, "failed to get file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		ext := filepath.Ext(header.Filename)
		if ext != ".yaml" && ext != ".yml" {
			http.Error(w, "only YAML files are allowed", http.StatusBadRequest)
			return
		}

		if err := t.LoadYAMLFromReader(file); err != nil {
			http.Error(w, fmt.Sprintf("failed to load YAML: %v", err), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		successResponse := map[string]interface{}{
			"success": true,
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleUploadContextsYaml godoc
// @Summary Загрузить contexts_app.yaml файл
// @Description Загружает YAML файл с контекстами (contexts_app.yaml) в систему
// @Tags YAML
// @Accept multipart/form-data
// @Produce json
// @Param yaml_file formData file true "YAML файл с контекстами"
// @Success 200 {object} models.SuccessResponseWithSuccesOnly "Успешная загрузка"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/uploadContextsYaml [post]
func HandleUploadContextsYaml(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, "failed to parse form", http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("yaml_file")
		if err != nil {
			http.Error(w, "failed to get file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		ext := filepath.Ext(header.Filename)
		if ext != ".yaml" && ext != ".yml" {
			http.Error(w, "only YAML files are allowed", http.StatusBadRequest)
			return
		}

		if err := t.LoadContextsYAMLFromReader(file); err != nil {
			http.Error(w, fmt.Sprintf("failed to load YAML: %v", err), http.StatusInternalServerError)
			return
		}

		t.UpdateContextsYAML()

		w.WriteHeader(http.StatusOK)
		successResponse := map[string]interface{}{
			"success": true,
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// Хэндлер для упаковки дерева в YAML и отправки его на фронт
/*func HandleUpdateContextsYaml(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "need PATCH",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		err := t.UpdateContextsYAML()
		if err != nil {
			fmt.Printf("❌ Ошибка обновления данных contexts_app.yaml: %v\n", err)

			w.WriteHeader(http.StatusInternalServerError)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Internal Server Error",
				"message": "error while updating tree: " + err.Error(),
			}

			if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
				fmt.Printf("❌ Ошибка формирования тела ответа: %v\n", err)
			}
		}

		successResponse := map[string]interface{}{
			"success": true,
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}*/

// HandleDownloadYaml godoc
// @Summary Скачать components.yaml файл
// @Description Скачивает YAML файл с компонентами (components.yaml)
// @Tags YAML
// @Produce application/x-yaml
// @Param filename query string false "Имя файла для скачивания" default(components.yaml)
// @Success 200 {string} binary "YAML файл"
// @Failure 500 {object} models.ErrorResponse "Ошибка генерации YAML"
// @Router /api/downloadTreeYaml [get]
func HandleDownloadYaml(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		filename := r.URL.Query().Get("filename")
		if filename == "" {
			filename = "components.yaml"
		}

		w.Header().Set("Content-Type", "application/x-yaml")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

		if err := t.WriteYAMLToWriter(w); err != nil {
			http.Error(w, fmt.Sprintf("Failed to generate YAML: %v", err), http.StatusInternalServerError)
			return
		}
	}
}

// HandleDownloadContextsYaml godoc
// @Summary Скачать contexts_app.yaml файл
// @Description Скачивает YAML файл с контекстами (contexts_app.yaml)
// @Tags YAML
// @Produce application/x-yaml
// @Param filename query string false "Имя файла для скачивания" default(contexts_app.yaml)
// @Success 200 {string} binary "YAML файл"
// @Failure 500 {object} models.ErrorResponse "Ошибка генерации YAML"
// @Router /api/downloadContextsYaml [get]
func HandleDownloadContextsYaml(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		filename := r.URL.Query().Get("filename")
		if filename == "" {
			filename = "components.yaml"
		}

		w.Header().Set("Content-Type", "application/x-yaml")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

		if err := t.WriteContextsYAMLToWriter(w); err != nil {
			http.Error(w, fmt.Sprintf("Failed to generate YAML: %v", err), http.StatusInternalServerError)
			return
		}
	}
}

// HandleTree godoc
// @Summary Получить дерево компонентов
// @Description Возвращает структуру дерева компонентов в JSON формате
// @Tags Components
// @Produce json
// @Success 200 {object} models.SuccessResponseWithDataOnly "Структура дерева компонентов"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка формирования дерева"
// @Router /api/getTree [get]
func HandleTree(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "need GET",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		data, err := t.BuildTreeAndWriteJSONTo()
		if err != nil {
			fmt.Printf("❌ Ошибка формирования дерева: %v\n", err)

			w.WriteHeader(http.StatusInternalServerError)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Internal Server Error",
				"message": "error while building a tree: " + err.Error(),
			}

			if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
				fmt.Printf("❌ Ошибка формирования тела ответа: %v\n", err)
			}
		}

		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		encoder.Encode(data)
	}
}

// HandleGetComponent godoc
// @Summary Получить компонент по пути
// @Description Возвращает данные компонента по указанному пути
// @Tags Components
// @Accept json
// @Produce json
// @Param request body models.GetComponentRequest true "Путь к компоненту"
// @Success 200 {object} models.ComponentResponse "Данные компонента"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 404 {object} models.ErrorResponse "Компонент не найден"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Router /api/getComponent [post]
func HandleGetComponent(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "need POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if len(body) == 0 {
			http.Error(w, "request body is empty", http.StatusBadRequest)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		pathValue, ok := data["path"]
		if !ok {
			http.Error(w, "missing 'path' parameter", http.StatusBadRequest)
			return
		}

		path, ok := pathValue.(string)
		if !ok {
			http.Error(w, "'path' must be a string", http.StatusBadRequest)
			return
		}

		path = strings.TrimSpace(path)
		if path == "" {
			http.Error(w, "'path' cannot be empty", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		yamlData, err := t.GetComponent(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Component Not Found",
				"message": err.Error(),
			}
			json.NewEncoder(w).Encode(errorResponse)
			return
		}

		successResponse := map[string]interface{}{
			"success": true,
			"component": map[string]interface{}{
				"path":  path,
				"data":  yamlData,
				"found": true,
			},
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleDeleteComponent godoc
// @Summary Удалить компонент
// @Description Удаляет компонент по указанному пути
// @Tags Components
// @Accept json
// @Produce json
// @Param request body models.DeleteComponentRequest true "Путь к компоненту для удаления"
// @Success 200 {object} models.DeleteComponentResponse "Компонент успешно удален"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 404 {object} models.ErrorResponse "Компонент не найден"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Router /api/deleteComponent [post]
func HandleDeleteComponent(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "need POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if len(body) == 0 {
			http.Error(w, "request body is empty", http.StatusBadRequest)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		pathValue, ok := data["path"]
		if !ok {
			http.Error(w, "missing 'path' parameter", http.StatusBadRequest)
			return
		}

		path, ok := pathValue.(string)
		if !ok {
			http.Error(w, "'path' must be a string", http.StatusBadRequest)
			return
		}

		path = strings.TrimSpace(path)
		if path == "" {
			http.Error(w, "'path' cannot be empty", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		err = t.DeleteComponent(path)
		if err != nil {
			fmt.Println(err.Error())

			w.WriteHeader(http.StatusNotFound)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Component deletion was not successful",
				"message": err.Error(),
			}
			json.NewEncoder(w).Encode(errorResponse)
			return
		}

		successResponse := map[string]interface{}{
			"success": true,
			"component": map[string]interface{}{
				"found": true,
			},
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleAddComponent godoc
// @Summary Добавить новый компонент
// @Description Создает новый компонент по указанному пути
// @Tags Components
// @Accept json
// @Produce json
// @Param request body models.AddComponentRequest true "Путь для нового компонента"
// @Success 200 {object} models.AddComponentResponse "Компонент успешно создан"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка создания компонента"
// @Router /api/addComponent [post]
func HandleAddComponent(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "need POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if len(body) == 0 {
			http.Error(w, "request body is empty", http.StatusBadRequest)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		pathValue, ok := data["path"]
		if !ok {
			http.Error(w, "missing 'path' parameter", http.StatusBadRequest)
			return
		}

		path, ok := pathValue.(string)
		if !ok {
			http.Error(w, "'path' must be a string", http.StatusBadRequest)
			return
		}

		path = strings.TrimSpace(path)
		if path == "" {
			http.Error(w, "'path' cannot be empty", http.StatusBadRequest)
			return
		}

		if ok := validateStringRegex(path); !ok {
			http.Error(w, "path is not valid", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		err = t.CreateNewComponent(path)
		if err != nil {
			fmt.Println(err.Error())

			w.WriteHeader(http.StatusInternalServerError)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Couldn't create a component",
				"message": err.Error(),
			}
			json.NewEncoder(w).Encode(errorResponse)
			return
		}

		successResponse := map[string]interface{}{
			"success": true,
			"component": map[string]interface{}{
				"path": path,
			},
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleUpdateComponent godoc
// @Summary Обновить компонент
// @Description Обновляет данные компонента по указанному пути
// @Tags Components
// @Accept json
// @Produce json
// @Param request body models.UpdateComponentRequest true "Путь к компоненту и новые данные YAML"
// @Success 200 {object} models.UpdateComponentResponse "Компонент успешно обновлен"
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка обновления компонента"
// @Router /api/updateComponent [post]
func HandleUpdateComponent(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "need POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "cannot read request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if len(body) == 0 {
			http.Error(w, "request body is empty", http.StatusBadRequest)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		pathValue, ok := data["path"]
		if !ok {
			http.Error(w, "missing 'path' parameter", http.StatusBadRequest)
			return
		}

		path, ok := pathValue.(string)
		if !ok {
			http.Error(w, "'path' must be a string", http.StatusBadRequest)
			return
		}

		path = strings.TrimSpace(path)
		if path == "" {
			http.Error(w, "'path' cannot be empty", http.StatusBadRequest)
			return
		}

		yamlData, ok := data["yaml"]
		if !ok {
			http.Error(w, "missing 'yaml' parameter", http.StatusBadRequest)
			return
		}

		yamlDataString, ok := yamlData.(string)
		if !ok {
			http.Error(w, "'yaml' must be a string", http.StatusBadRequest)
			return
		}

		yamlDataString = strings.TrimSpace(yamlDataString)
		if path == "" {
			http.Error(w, "'yaml' cannot be empty", http.StatusBadRequest)
			return
		}

		var yamlDataMapInterface map[string]interface{}
		err = yaml.Unmarshal([]byte(yamlDataString), &yamlDataMapInterface)
		if err != nil {
			http.Error(w, "couldn't unmarshal 'yaml' data", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		err = t.UpdateComponent(path, yamlDataMapInterface)
		if err != nil {
			fmt.Println(err.Error())

			w.WriteHeader(http.StatusInternalServerError)
			errorResponse := map[string]interface{}{
				"success": false,
				"error":   "Couldn't update a component",
				"message": err.Error(),
			}
			json.NewEncoder(w).Encode(errorResponse)
			return
		}

		successResponse := map[string]interface{}{
			"success": true,
			"component": map[string]interface{}{
				"path": path,
				"data": yamlDataString,
			},
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleCheckFilesUploadStatus godoc
// @Summary Проверить статусы загрузки файлов
// @Description Возвращает статусы загрузки files components.yaml и contexts_app.yaml
// @Tags System
// @Produce json
// @Success 200 {object} models.FileStatusResponse "Статусы файлов"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Router /api/filesStatus [get]
func HandleCheckFilesUploadStatus(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "need GET", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		componentsFileUploadStatus, contextsFileUploadStatus := t.CheckFilesUploadStatuses()

		successResponse := map[string]interface{}{
			"success":          true,
			"componentsStatus": componentsFileUploadStatus,
			"contextsStatus":   contextsFileUploadStatus,
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// HandleReloadFiles godoc
// @Summary Перезагрузить файлы
// @Description Перезагружает YAML файлы (components.yaml и contexts_app.yaml) из файловой системы
// @Tags System
// @Produce json
// @Success 200 {object} models.SuccessResponseWithSuccesOnly "Файлы успешно перезагружены"
// @Failure 405 {object} models.ErrorResponse "Метод не разрешен"
// @Failure 500 {object} models.ErrorResponse "Ошибка перезагрузки"
// @Router /api/reloadFiles [get]
func HandleReloadFiles(t *service.DochubTree) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "need GET", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := t.ReloadFiles(); err != nil {
			http.Error(w, fmt.Sprintf("Failed to reload YAML-files: %v", err), http.StatusInternalServerError)
			return
		}

		successResponse := map[string]interface{}{
			"success": true,
		}
		json.NewEncoder(w).Encode(successResponse)
	}
}

// ===== Дополнительные функции =====
func validateStringRegex(s string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	return re.MatchString(s)
}

func Cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
