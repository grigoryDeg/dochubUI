package main

import (
	"fmt"
	"log"
	"net/http"
	_ "profile/docs"
	"profile/internal/handler"
	"profile/internal/service"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Dochub API
// @version 1.0
// @description API для управления YAML файлами компонентов и контекстов
// @host localhost:8080
// @BasePath /
func main() {
	tree, err := service.NewDochubTree("../components.yaml")
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/uploadTreeYaml", handler.HandleUploadYaml(tree))
	mux.HandleFunc("/api/downloadTreeYaml", handler.HandleDownloadYaml(tree))
	mux.HandleFunc("/api/getTree", handler.HandleTree(tree))
	mux.HandleFunc("/api/getComponent", handler.HandleGetComponent(tree))
	mux.HandleFunc("/api/addComponent", handler.HandleAddComponent(tree))
	mux.HandleFunc("/api/deleteComponent", handler.HandleDeleteComponent(tree))
	mux.HandleFunc("/api/updateComponent", handler.HandleUpdateComponent(tree))

	mux.HandleFunc("/api/uploadContextsYaml", handler.HandleUploadContextsYaml(tree))
	// mux.HandleFunc("/api/updateContextsYaml", handler.HandleUpdateContextsYaml(tree))
	mux.HandleFunc("/api/downloadContextsYaml", handler.HandleDownloadContextsYaml(tree))

	mux.HandleFunc("/api/filesStatus", handler.HandleCheckFilesUploadStatus(tree))

	mux.HandleFunc("/api/reloadFiles", handler.HandleReloadFiles(tree))

	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	corsMuxHandler := handler.Cors(mux)

	log.Println("🖥️ UI будет доступен на http://localhost:3000...")
	log.Println("🌐 Сервер слушает на http://localhost:8080...")
	log.Println("📃 Swagger UI: http://localhost:8080/swagger/index.html")

	http.ListenAndServe(":8080", corsMuxHandler)
}
