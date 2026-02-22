package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"profile/internal/models"
	"strings"

	"github.com/goccy/go-yaml"
)

type DochubTree struct {
	doc       yaml.MapSlice
	contexts  models.Config
	appConfig *models.AppConfig
}

func NewDochubTree(filepath string) (*DochubTree, error) {
	var doc yaml.MapSlice

	cfg, err := LoadConfig("./config/app.yaml")
	if err != nil {
		return nil, err
	}

	return &DochubTree{
		doc:       doc,
		appConfig: cfg,
	}, nil
}

// Загрузить конфиг для Archdocs
func LoadConfig(path string) (*models.AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg models.AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Загрузить YAML (components.yaml) из io.Reader
func (t *DochubTree) LoadYAMLFromReader(reader io.Reader) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		fmt.Printf("❌ Ошибка чтения из io.Reader: %s\n", err.Error())
		return fmt.Errorf("failed to read from reader: %w", err)
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		fmt.Printf("❌ Ошибка декодирования YAML: %s\n", err.Error())
		return fmt.Errorf("error unmarshalling YAML: %w", err)
	}

	componentsRaw, exists := raw["components"]
	if !exists {
		fmt.Printf("❌ Ошибка: ключ 'components' не найден\n")
		return fmt.Errorf("key 'components' not found in YAML")
	}

	components, ok := componentsRaw.(map[string]interface{})
	if !ok {
		fmt.Printf("❌ Ошибка: у ключа 'components' другой тип, не map\n")
		return fmt.Errorf("components is not a map, type: %T", componentsRaw)
	}

	var componentsMapSlice yaml.MapSlice

	for path, item := range components {
		_, componentType := defineEntity(path)
		if component, ok := item.(map[string]interface{}); ok {
			newItem := yaml.MapItem{
				Key:   path,
				Value: convertMapToMapSlice(componentType, component),
			}
			componentsMapSlice = append(componentsMapSlice, newItem)
		}
	}

	var newDoc yaml.MapSlice

	for key, value := range raw {
		if key == "components" {
			continue
		}
		newDoc = append(newDoc, yaml.MapItem{
			Key:   key,
			Value: value,
		})
	}

	newDoc = append(newDoc, yaml.MapItem{
		Key:   "components",
		Value: componentsMapSlice,
	})

	hasComponents := false
	for _, item := range newDoc {
		if key, ok := item.Key.(string); ok && key == "components" {
			hasComponents = true
			if _, ok := item.Value.(yaml.MapSlice); !ok {
				fmt.Printf("❌ Ошибка: компоненты не преобразованы в MapSlice\n")
				return fmt.Errorf("components not converted to MapSlice")
			}
			break
		}
	}

	if !hasComponents {
		fmt.Printf("❌ Ошибка: структура загруженного YAML не валидна\n")
		return fmt.Errorf("structure of uploaded YAML is invalid")
	}

	fmt.Println("✅ YAML успешно загружен и распаршен")
	t.doc = newDoc
	return nil
}

// Загрузить YAML (contexts_app.yaml) из io.Reader
func (t *DochubTree) LoadContextsYAMLFromReader(reader io.Reader) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		fmt.Printf("❌ Ошибка чтения из io.Reader: %s\n", err.Error())
		return fmt.Errorf("failed to read from reader: %w", err)
	}

	var contextsStruct models.Config

	if err := yaml.Unmarshal(data, &contextsStruct); err != nil {
		fmt.Printf("❌ Ошибка декодирования YAML: %s\n", err.Error())
		return fmt.Errorf("error umarshalling YAML: %w", err)
	}

	//fmt.Println(contextsStruct)

	t.contexts = contextsStruct
	return nil
}

// Обновить YAML (contexts_app.yaml) на основе текущего состояния дерева (doc). Вовзварщает только актуальные элементы
func (t *DochubTree) UpdateContextsYAML() error {
	var namespaces []string
	var components []string

	for _, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if comps, ok := item.Value.(yaml.MapSlice); ok {
				for _, compItem := range comps {
					if key, ok := compItem.Key.(string); ok {
						_, entity := defineEntity(key)
						if entity == "namespace" || entity == "user" || entity == "admin" {
							namespaces = append(namespaces, key)
						}
						if entity == "service" || entity == "user" || entity == "admin" {
							components = append(components, key)
						}
					}
				}
				break
			}
		}
	}

	contextsApp := t.contexts.ContextsApp

	if len(contextsApp) == 0 {
		fmt.Printf("❌ Ошибка: данные 'contexts_app.yaml' не загружены!\n")
		return fmt.Errorf("there's no data of 'contexts_app.yaml'. Please upload contexts")
	}

	contextKey, found := findFirstSuffixKey(contextsApp, ".context")
	if !found {
		fmt.Printf("❌ Ошибка: ключ c суффиксом '.context' не найден - структура не валидна\n")
		return fmt.Errorf("yaml structure is not valid. There's no element with suffix '.context'")
	}

	componentKey, found := findFirstSuffixKey(contextsApp, ".component")
	if !found {
		fmt.Printf("❌ Ошибка: ключ c суффиксом '.component' не найден - структура не валидна\n")
		return fmt.Errorf("yaml structure is not valid. There's no element with suffix '.component'")
	}

	if contextObj, exists := contextsApp[contextKey]; exists {
		contextObj.Components = namespaces
		contextsApp[contextKey] = contextObj
	}

	if componentObj, exists := contextsApp[componentKey]; exists {
		componentObj.Components = components
		contextsApp[componentKey] = componentObj
	}

	t.contexts.ContextsApp = contextsApp

	return nil
}

// Записать YAML (components.yaml) в io.Writer
func (t *DochubTree) WriteYAMLToWriter(writer io.Writer) error {

	data, err := yaml.Marshal(t.doc)
	if err != nil {
		fmt.Printf("❌ Ошибка кодирования в YAML: %s\n", err.Error())
		return fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	_, err = writer.Write(data)
	if err != nil {
		fmt.Printf("❌ Ошибка записи в io.Writer: %s\n", err.Error())
		return fmt.Errorf("failed to write YAML: %w", err)
	}

	fmt.Println("✅ Дерево успешно закодировано в YAML отправлено на скачивание")

	return nil
}

// Записать YAML (contexts_app.yaml) в io.Writer
func (t *DochubTree) WriteContextsYAMLToWriter(writer io.Writer) error {
	if len(t.contexts.ContextsApp) == 0 {
		fmt.Printf("❌ Ошибка: данные 'contexts_app.yaml' не загружены!\n")
		return fmt.Errorf("there's no data of 'contexts_app.yaml'. Please upload contexts")
	}

	err := t.UpdateContextsYAML()
	if err != nil {
		fmt.Printf("❌ Ошибка обновления структуры контекстов: %s\n", err.Error())
		return fmt.Errorf("failed to update contexts structure: %w", err)
	}

	data, err := yaml.Marshal(t.contexts)
	if err != nil {
		fmt.Printf("❌ Ошибка кодирования в YAML: %s\n", err.Error())
		return fmt.Errorf("failed to marshal to YAML: %w", err)
	}

	_, err = writer.Write(data)
	if err != nil {
		fmt.Printf("❌ Ошибка записи в io.Writer: %s\n", err.Error())
		return fmt.Errorf("failed to write YAML: %w", err)
	}

	fmt.Println("✅ Структура контекстов успешно закодирована в YAML отправлена на скачивание")

	return nil
}

// Упаковать дерево в JSON и отправить на фронт
func (t *DochubTree) BuildTreeAndWriteJSONTo() (map[string]interface{}, error) {
	var components yaml.MapSlice

	for _, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if comps, ok := item.Value.(yaml.MapSlice); ok {
				components = comps
				break
			}
		}
	}

	if components == nil {
		fmt.Printf("❌ Ошибка: ключ 'components' не найден - структура не валидна\n")
		return nil, fmt.Errorf("yaml structure is not valid. There's no element called 'components'")
	}

	var lines []string
	for _, item := range components {
		if key, ok := item.Key.(string); ok {
			lines = append(lines, key)
		}
	}

	data := make(map[string]interface{})

	for _, line := range lines {
		if !strings.Contains(line, ".") {
			if _, exists := data[line]; !exists {
				data[line] = map[string]interface{}{
					"_value": line,
				}
			}
			continue
		}

		parts := strings.Split(line, ".")
		if len(parts) == 0 {
			continue
		}

		current := data

		for i := 0; i < len(parts); i++ {
			part := parts[i]
			isLast := i == len(parts)-1

			if existing, exists := current[part]; exists {
				if childMap, ok := existing.(map[string]interface{}); ok {
					current = childMap
				} else {
					newMap := make(map[string]interface{})
					newMap["_value"] = existing
					current[part] = newMap
					current = newMap
				}

				if isLast {
					current["_value"] = line
				}
			} else {
				newMap := make(map[string]interface{})
				current[part] = newMap
				current = newMap

				if isLast {
					current["_value"] = line
				}
			}
		}
	}

	fmt.Printf("✅ Дерево успешно сформировано, закодировано в JSON и отправлено на фронт\n")

	return data, nil
}

// Проверить статус загрузки файлов components.yaml и contexts_app.yaml
func (t *DochubTree) CheckFilesUploadStatuses() (bool, bool) {
	compStatus := false
	contextsStatus := false
	if len(t.contexts.ContextsApp) != 0 {
		contextsStatus = true
	}

	if len(t.doc) != 0 {
		compStatus = true
	}

	return compStatus, contextsStatus
}

// ===== CRUD для компонентов =====

// CREATE. Создать новый компонент с дефолтной структурой
func (t *DochubTree) CreateNewComponent(path string) error {
	title, componentType := defineEntity(path)
	componentData := models.GetDataStructureModel(componentType, title)

	return t.AddComponent(path, componentType, componentData)
}

// CREATE. Добавить новый компонент в структуру
func (t *DochubTree) AddComponent(path, componentType string, data map[string]interface{}) error {
	var componentsIndex = -1
	var components yaml.MapSlice

	for i, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			componentsIndex = i
			if compSlice, ok := item.Value.(yaml.MapSlice); ok {
				components = compSlice
			}
			break
		}
	}

	if componentsIndex == -1 {
		componentsIndex = len(t.doc)
		components = yaml.MapSlice{}
		t.doc = append(t.doc, yaml.MapItem{
			Key:   "components",
			Value: components,
		})
	}

	for _, compItem := range components {
		if existingPath, ok := compItem.Key.(string); ok && existingPath == path {
			fmt.Printf("❌ Ошибка: компонент '%s' уже существует\n", path)
			return fmt.Errorf("component '%s' already exists", path)
		}
	}

	newItem := yaml.MapItem{
		Key:   path,
		Value: convertMapToMapSlice(componentType, data),
	}

	components = append(components, newItem)

	t.doc[componentsIndex] = yaml.MapItem{
		Key:   "components",
		Value: components,
	}

	fmt.Printf("✅ Компонент '%s' успешно добавлен\n", path)

	return nil
}

// READ. Получить YAML компонента в 'string'
func (t *DochubTree) GetComponent(path string) (string, error) {
	var components yaml.MapSlice

	for _, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if comps, ok := item.Value.(yaml.MapSlice); ok {
				components = comps
				break
			}
		}
	}

	if components == nil {
		fmt.Printf("❌ Ошибка: ключ 'components' не найден или структура не является MapSlice\n")
		return "", fmt.Errorf("'components' key was not found or not MapSlice")
	}

	for _, compItem := range components {
		if compPath, ok := compItem.Key.(string); ok && compPath == path {

			output := yaml.MapSlice{
				{Key: path, Value: compItem.Value},
			}

			yamlBytes, err := yaml.Marshal(output)
			if err != nil {
				fmt.Printf("❌ Ошибка кодирования в YAML: %s\n", err.Error())
				return "", err
			}

			yamlString := string(yamlBytes)
			fmt.Printf("✅ Компонент '%s' найден\n", path)
			return yamlString, nil
		}
	}

	fmt.Printf("❌ Компонент '%s' не найден\n", path)
	return "", fmt.Errorf("❌ component '%s' was not found", path)
}

// DELETE. Удалить компонент по определенному пути
func (t *DochubTree) DeleteComponent(path string) error {
	for i, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if components, ok := item.Value.(yaml.MapSlice); ok {

				var newComponents yaml.MapSlice
				deletedCount := 0

				// Каскадное удаление (со всеми вложенными элементами)
				for _, compItem := range components {
					if compPath, ok := compItem.Key.(string); ok {
						if compPath == path || strings.HasPrefix(compPath, path+".") {
							deletedCount++
							continue
						}
						newComponents = append(newComponents, compItem)
					}
				}

				if deletedCount == 0 {
					fmt.Printf("❌ Компонент '%s' не найден\n", path)
					return fmt.Errorf("component '%s' was not found", path)
				}

				t.doc[i] = yaml.MapItem{
					Key:   "components",
					Value: newComponents,
				}

				fmt.Printf("✅ Компонент '%s' успешно удален\n", path)
				return nil
			}
		}
	}

	fmt.Printf("❌ Ошибка: ключ 'components' не найден - структура не валидна\n")
	return fmt.Errorf("section 'components' was not found")
}

// UPDATE. Обновить существующий компонент
func (t *DochubTree) UpdateComponent(path string, updates map[string]interface{}) error {
	for i, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if components, ok := item.Value.(yaml.MapSlice); ok {
				for j, compItem := range components {
					if compPath, ok := compItem.Key.(string); ok && compPath == path {
						cleanData := extractComponentData(updates, path)

						_, componentType := defineEntity(path)
						updatedValue := convertMapToMapSlice(componentType, cleanData)

						components[j] = yaml.MapItem{
							Key:   compPath,
							Value: updatedValue,
						}

						t.doc[i] = yaml.MapItem{
							Key:   "components",
							Value: components,
						}

						fmt.Printf("✅ Компонент '%s' успешно обновлен\n", path)
						return nil
					}
				}
				fmt.Printf("❌ Компонент '%s' не найден\n", path)
				return fmt.Errorf("component '%s' not found", path)
			}
		}
	}
	fmt.Printf("❌ Ошибка: ключ 'components' не найден - структура не валидна\n")
	return fmt.Errorf("components section not found")
}

// ===== Дополнительные функции =====

// Рекурсивно конвертировать interface{} в yaml.MapSlice
func convertToMapSlice(data interface{}) interface{} {

	switch v := data.(type) {
	case map[string]interface{}:
		// ctr_map_string_interface++
		result := make(yaml.MapSlice, 0, len(v))
		for key, value := range v {
			result = append(result, yaml.MapItem{
				Key:   key,
				Value: convertToMapSlice(value),
			})
		}
		return result

	case []interface{}:
		// ctr_arr_interface++
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = convertToMapSlice(item)
		}
		return result

	default:
		return v
	}
}

// Вспомогательная функция для конвертации map в MapSlice
func convertMapToMapSlice(componentType string, data map[string]interface{}) yaml.MapSlice {
	result := make(yaml.MapSlice, 0, len(data))
	orderedKeys := []string{"title", "entity", "type"}

	switch componentType {
	case "root":
		orderedKeys = []string{
			"title", "entity", "type",
		}
	case "node":
		orderedKeys = []string{
			"title", "entity", "type",
		}
	case "service":
		orderedKeys = []string{
			"title", "entity", "type", "aspects", "aspects_app",
			"basic", "team", "technical", "dependencies", "metrics",
			"resources", "monitoring", "meta", "links",
		}
	case "database":
		orderedKeys = []string{
			"title", "entity", "type", "database",
		}
	case "kafka":
		orderedKeys = []string{
			"title", "entity", "type", "aspects", "aspects_app",
			"name", "id", "version", "status", "environment",
			"technical", "topics", "performance", "resources",
			"monitoring", "integrations",
		}
	case "system":
		orderedKeys = []string{
			"title", "entity", "type", "aspects", "aspects_app",
			"name", "id", "version", "status", "purpose",
			"criticality", "teams", "resources", "services",
			"metrics", "incidents",
		}
	case "namespace":
		orderedKeys = []string{
			"title", "entity", "type",
		}
	}

	for _, key := range orderedKeys {
		if value, exists := data[key]; exists {
			result = append(result, yaml.MapItem{
				Key:   key,
				Value: convertValueToYAML(componentType, value),
			})
		}
	}

	for key, value := range data {
		alreadyAdded := false
		for _, orderedKey := range orderedKeys {
			if key == orderedKey {
				alreadyAdded = true
				break
			}
		}

		if !alreadyAdded {
			result = append(result, yaml.MapItem{
				Key:   key,
				Value: convertValueToYAML(componentType, value),
			})
		}
	}

	return result
}

// Рекурсивная конвертация значений
func convertValueToYAML(componentType string, value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		return convertMapToMapSlice(componentType, v)

	case []interface{}:
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = convertValueToYAML(componentType, item)
		}
		return result

	default:
		return v
	}
}

// Получить "последнюю часть" компонента. Его title
func getLastPart(s string) (string, bool) {
	s = strings.Trim(s, ".")

	if s == "" || !strings.Contains(s, ".") {
		return s, true
	}

	parts := strings.Split(s, ".")

	return parts[len(parts)-1], false
}

// Вспомогательная функция для извлечения данных компонента при апдейте (если они под ключом path)
func extractComponentData(data map[string]interface{}, path string) map[string]interface{} {
	if nestedData, exists := data[path]; exists {
		if nestedMap, ok := nestedData.(map[string]interface{}); ok {
			return nestedMap
		}
	}

	return data
}

// Определить сущность компонента. Возвращает title и entity
func defineEntity(path string) (string, string) {
	entity, isRoot := getLastPart(path)

	if isRoot {
		switch entity {
		case "admin":
			return entity, "admin"
		case "user":
			return entity, "user"
		default:
			return entity, "root"
		}
	}

	switch entity {
	case "system":
		return entity, "systemContainer"
	case "namespace":
		return entity, "namespaceContainer"
	case "service":
		return entity, "serviceContainer"
	case "kafka":
		return entity, "kafkaContainer"
	case "message_broker":
		return entity, "messageBrokerContainer"
	case "db":
		return entity, "databaseContainer"
	}

	if strings.Contains(path, ".service.") {
		return entity, "service"
	} else if strings.Contains(path, ".db.") {
		return entity, "database"
	} else if strings.Contains(path, ".kafka.") || strings.Contains(path, ".message_broker.") {
		return entity, "kafka"
	} else if strings.Contains(path, ".namespace.") {
		return entity, "namespace"
	} else if strings.Contains(path, ".system.") {
		return entity, "system"
	}

	return entity, "node"
}

// Найти в мапе ключ с суффиксом
func findFirstSuffixKey(ctxMap map[string]models.Context, suffix string) (string, bool) {
	for key := range ctxMap {
		if strings.HasSuffix(key, suffix) {
			return key, true
		}
	}

	return "", false
}

// Перезаписать файлы
func (t *DochubTree) ReloadFiles() error {
	if err := t.UpdateContextsYAML(); err != nil {
		return fmt.Errorf("failed to update 'contexts_app.yaml': %w", err)
	}
	dir := t.appConfig.RootDir

	if dir == "" {
		return fmt.Errorf("failed to get data from root config of archdocs destinition")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	componentsPath := filepath.Join(dir, "components.yaml")
	componentsData, err := yaml.Marshal(t.doc)
	if err != nil {
		return fmt.Errorf("failed to marshal components to YAML: %w", err)
	}

	if err := os.WriteFile(componentsPath, componentsData, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", componentsPath, err)
	}

	contextsAppData := map[string]interface{}{
		"imports":      t.contexts.Imports,
		"contexts_app": t.contexts.ContextsApp,
	}

	contextsPath := filepath.Join(dir, "contexts_app.yaml")
	contextsYamlData, err := yaml.Marshal(contextsAppData)
	if err != nil {
		return fmt.Errorf("failed to marshal contexts to YAML: %w", err)
	}

	if err := os.WriteFile(contextsPath, contextsYamlData, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", contextsPath, err)
	}

	fmt.Printf("✅ Файлы успешно перезаписаны:\n- %s\n- %s\n", componentsPath, contextsPath)

	return nil
}

// ===== DEPRICATED =====

// Загрузить YAML из файла
func LoadDochubTreeFromFile(filepath string) (*DochubTree, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var raw interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	converted := convertToMapSlice(raw)

	doc, ok := converted.(yaml.MapSlice)
	if !ok {
		return nil, fmt.Errorf("error converting to MapSlice")
	}

	for _, item := range doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if _, ok := item.Value.(yaml.MapSlice); ok {
				fmt.Println("✅ YAML успешно распаршен")
				return &DochubTree{
					doc: doc,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("structure of YAML is invalid. It must have key 'components'")
}

// Обновить YAML (contexts_app.yaml) на основе текущего состояния дерева (doc) // эта функция только добавляет элементы! не предусматривает удаление
/*func (t *DochubTree) UpdateContextsYAML() error {
	var components yaml.MapSlice

	for _, item := range t.doc {
		if key, ok := item.Key.(string); ok && key == "components" {
			if comps, ok := item.Value.(yaml.MapSlice); ok {
				components = comps
				break
			}
		}
	}

	if components == nil {
		fmt.Printf("❌ Ошибка: ключ 'components' не найден - структура не валидна\n")
		return fmt.Errorf("yaml structure is not valid. There's no element called 'components'")
	}

	contextsApp := t.contexts.ContextsApp

	if len(contextsApp) == 0 {
		fmt.Printf("❌ Ошибка: данные 'contexts_app.yaml' не загружены!\n")
		return fmt.Errorf("there's no data of 'contexts_app.yaml'. Please upload contexts")
	}

	contextKey, found := findFirstSuffixKey(contextsApp, ".context")
	if !found {
		fmt.Printf("❌ Ошибка: ключ c суффиксом '.context' не найден - структура не валидна\n")
		return fmt.Errorf("yaml structure is not valid. There's no element with suffix '.context'")
	}

	componentKey, found := findFirstSuffixKey(contextsApp, ".component")
	if !found {
		fmt.Printf("❌ Ошибка: ключ c суффиксом '.component' не найден - структура не валидна\n")
		return fmt.Errorf("yaml structure is not valid. There's no element with suffix '.component'")
	}

	var linesNamespace, linesComponent []string
	for _, item := range components {
		if key, ok := item.Key.(string); ok {
			_, entity := defineEntity(key)
			if entity == "namespace" {
				linesNamespace = append(linesNamespace, key)
			}

			if entity == "service" || entity == "database" || entity == "kafka" {
				linesComponent = append(linesComponent, key)
			}
		}
	}

	if contextObj, exists := contextsApp[contextKey]; exists {
		for _, val := range linesNamespace {
			foundComp := false
			for _, contextComponent := range contextObj.Components {
				if contextComponent == val {
					foundComp = true
					break
				}
			}

			if !foundComp {
				contextObj.Components = append(contextObj.Components, val)
			}
		}
		contextsApp[contextKey] = contextObj
	}

	if componentObj, exists := contextsApp[componentKey]; exists {
		for _, val := range linesComponent {
			foundComp := false
			for _, componentsComponent := range componentObj.Components {
				if componentsComponent == val {
					foundComp = true
					break
				}
			}

			if !foundComp {
				componentObj.Components = append(componentObj.Components, val)
			}
		}
		contextsApp[componentKey] = componentObj
	}

	t.contexts.ContextsApp = contextsApp

	return nil
}*/
