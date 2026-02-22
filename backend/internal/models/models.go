package models

import "maps"

// ===== КОНФИГ ДЛЯ РУТА ARCHDOCS =====s

type AppConfig struct {
	RootDir string `yaml:"root_dir"`
}

// ===== КОНФИГ ДЛЯ ДИАГРАММЫ КОНТЕКСТОВ (contexts_app.yaml) =====s

type Config struct {
	Imports     []string           `yaml:"imports"`
	ContextsApp map[string]Context `yaml:"contexts_app"`
}

type Context struct {
	Title      string   `yaml:"title"`
	ExtraLinks bool     `yaml:"extra-links"`
	Components []string `yaml:"components"`
	Location   string   `yaml:"location"`
}

// ===== СТРУКТУРЫ ДАННЫХ ДЛЯ НОВЫХ КОМПОНЕНТОВ =====

var serviceData = map[string]interface{}{
	"title":       "", // to fill
	"entity":      "component",
	"type":        "service",
	"aspects":     "N/D",
	"aspects_app": "N/D",
	"basic": map[string]interface{}{
		"name":        "N/D",
		"id":          "N/D",
		"version":     "N/D",
		"environment": "N/D",
		"status":      "N/D",
		"description": "N/D",
	},
	"team": map[string]interface{}{
		"owner":      "N/D",
		"developer":  "N/D",
		"wbband":     "N/D",
		"repository": "N/D",
		"department": "N/D",
		"contacts":   "N/D",
	},
	"technical": map[string]interface{}{
		"language":    "N/D",
		"framework":   "N/D",
		"database":    "N/D",
		"cache":       "N/D",
		"config":      "N/D",
		"logging":     "N/D",
		"metrics":     "N/D",
		"api_version": "N/D",
	},
	"dependencies": []interface{}{
		map[string]interface{}{
			"name":         "N/D",
			"version":      "N/D",
			"purpose":      "N/D",
			"status":       "N/D",
			"criticality":  "N/D",
			"health_check": "N/D",
		},
	},
	"metrics": map[string]interface{}{
		"availability": "N/D",
		"latency":      "N/D",
		"rps":          "N/D",
		"error_rate":   "N/D",
	},
	"resources": map[string]interface{}{
		"cpu":      "N/D",
		"memory":   "N/D",
		"disk":     "N/D",
		"replicas": "N/D",
	},
	"monitoring": map[string]interface{}{
		"grafana":    "N/D",
		"prometheus": "N/D",
		"alerts": []interface{}{
			map[string]interface{}{
				"level":       "N/D",
				"rule":        "N/D",
				"description": "N/D",
			},
		},
	},
	"meta": map[string]interface{}{
		"created_at": "N/D",
		"updated_at": "N/D",
		"version":    "N/D",
	},
	"links": []interface{}{},
}

var databaseData = map[string]interface{}{
	"title":  "", // to fill
	"entity": "component",
	"type":   "database",
	"database": map[string]interface{}{
		"name":        "N/D",
		"id":          "N/D",
		"type":        "MongoDB",
		"status":      "N/D",
		"environment": "N/D",
		"technical": map[string]interface{}{
			"version":      "N/D",
			"dataModel":    "N/D",
			"schema":       "N/D",
			"cluster":      "N/D",
			"replication":  "N/D",
			"sharding":     "N/D",
			"backup":       "N/D",
			"accessPolicy": "N/D",
		},
		"schema": []interface{}{
			map[string]interface{}{
				"name":        "N/D",
				"description": "N/D",
				"fields": []interface{}{
					map[string]interface{}{
						"name":        "N/D",
						"type":        "N/D",
						"description": "N/D",
					},
				},
			},
		},
		"performance": map[string]interface{}{
			"dataSize":      "N/D",
			"recordCount":   "N/D",
			"avgQueryTime":  "N/D",
			"peakLoad":      "N/D",
			"indexes":       "N/D",
			"optimizations": "N/D",
		},
		"resources": map[string]interface{}{
			"cpu":     "N/D",
			"memory":  "N/D",
			"disk":    "N/D",
			"network": "N/D",
		},
		"monitoring": map[string]interface{}{
			"grafana":    "N/D",
			"prometheus": "N/D",
			"alerts": []interface{}{
				map[string]interface{}{
					"level": "N/D",
					"rule":  "N/D",
				},
			},
		},
		"links": []interface{}{},
	},
}

var kafkaData = map[string]interface{}{
	"title":       "", // to fill
	"entity":      "component",
	"type":        "message_broker",
	"aspects":     "N/D",
	"aspects_app": "N/D",
	"name":        "N/D",
	"id":          "N/D",
	"version":     "N/D",
	"status":      "N/D",
	"environment": "N/D",
	"technical": map[string]interface{}{
		"version":       "N/D",
		"protocol":      "N/D",
		"cluster":       "N/D",
		"replication":   "N/D",
		"deliveryModel": "N/D",
		"accessPolicy":  "N/D",
		"backup":        "N/D",
		"persistence":   "N/D",
	},
	"topics": []interface{}{
		map[string]interface{}{
			"name":              "N/D",
			"type":              "N/D",
			"description":       "N/D",
			"partitions":        "N/D",
			"replicationFactor": "N/D",
			"retentionPolicy":   "N/D",
			"messageSize":       "N/D",
		},
	},
	"performance": map[string]interface{}{
		"throughput":     "N/D",
		"latency":        "N/D",
		"maxMessageSize": "N/D",
		"peakLoad":       "N/D",
	},
	"resources": map[string]interface{}{
		"cpu":     "N/D",
		"memory":  "N/D",
		"disk":    "N/D",
		"network": "N/D",
	},
	"monitoring": map[string]interface{}{
		"grafana":    "N/D",
		"prometheus": "N/D",
		"alerts": []interface{}{
			map[string]interface{}{
				"level": "N/D",
				"rule":  "N/D",
			},
		},
	},
	"integrations": []interface{}{
		map[string]interface{}{
			"name":        "N/D",
			"type":        "N/D",
			"description": "N/D",
			"direction":   "N/D",
		},
	},
	"links": []interface{}{},
}

var namespaceData = map[string]interface{}{
	"title":  "", // to fill
	"entity": "package",
	"type":   nil,
}

var systemData = map[string]interface{}{
	"title":       "", // to fill
	"entity":      "component",
	"type":        "system",
	"aspects":     "N/D",
	"aspects_app": "N/D",
	"name":        "N/D",
	"id":          "N/D",
	"version":     "N/D",
	"status":      "N/D",
	"purpose":     "N/D",
	"criticality": "N/D",
	"teams": map[string]interface{}{
		"owner":     "N/D",
		"developer": "N/D",
		"support":   "N/D",
	},
	"resources": map[string]interface{}{
		"documentation": "N/D",
		"repository":    "N/D",
		"wiki":          "N/D",
		"jira":          "N/D",
	},
	"services": []interface{}{
		map[string]interface{}{
			"name":        "N/D",
			"id":          "N/D",
			"version":     "N/D",
			"status":      "N/D",
			"description": "N/D",
		},
	},
	"metrics": map[string]interface{}{
		"availability":  "N/D",
		"response_time": "N/D",
		"throughput":    "N/D",
	},
	"incidents": map[string]interface{}{
		"critical": "N/D",
		"high":     "N/D",
		"medium":   "N/D",
		"low":      "N/D",
	},
	"links": []interface{}{},
}

var systemContainerData = map[string]interface{}{
	"title":  "СИСТЕМА",
	"entity": "package",
	"type":   nil,
}

var namespaceContainerData = map[string]interface{}{
	"title":  "НЕЙМСПЕЙС",
	"entity": "package",
	"type":   nil,
}

var serviceContainerData = map[string]interface{}{
	"title":  "СЕРВИС",
	"entity": "component",
	"type":   "service",
}

var kafkaContainerData = map[string]interface{}{
	"title":  "KAFKA",
	"entity": "component",
	"type":   "message_broker",
}

var messageBrokerContainerData = map[string]interface{}{
	"title":  "KAFKA",
	"entity": "component",
	"type":   "message_broker",
}

var databaseContainerData = map[string]interface{}{
	"title":  "БАЗА ДАННЫХ",
	"entity": "component",
	"type":   "database",
}

var nodeContainerData = map[string]interface{}{
	"title":  "", // to fill
	"entity": "package",
	"type":   nil,
}

// Получить структуру добавляемого компонента
func GetDataStructureModel(dataType, title string) map[string]interface{} {
	var container map[string]interface{}
	switch dataType {
	case "systemContainer":
		container = maps.Clone(systemContainerData)
	case "namespaceContainer":
		container = maps.Clone(namespaceContainerData)
	case "serviceContainer":
		container = maps.Clone(serviceContainerData)
	case "kafkaContainer":
		container = maps.Clone(kafkaContainerData)
	case "messageBrokerContainer":
		container = maps.Clone(messageBrokerContainerData)
	case "databaseContainer":
		container = maps.Clone(databaseContainerData)
	case "service":
		container = maps.Clone(serviceData)
		container["title"] = title
	case "database":
		container = maps.Clone(databaseData)
		container["title"] = title
	case "kafka":
		container = maps.Clone(kafkaData)
		container["title"] = title
	case "message_broker":
		container = maps.Clone(kafkaData)
		container["title"] = title
	case "system":
		container = maps.Clone(systemData)
		container["title"] = title
	case "namespace":
		container = maps.Clone(namespaceData)
		container["title"] = title
	default:
		container = maps.Clone(nodeContainerData)
		container["title"] = title
	}
	return container
}
