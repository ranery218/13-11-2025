package statusservice

import (
	"context"
	"net/http"
	httpchecker "status-service/internal/infrastructure/link_checker/http_checker"
	infile "status-service/internal/infrastructure/repository/in_file"
	transporthttp "status-service/internal/transport/http"
	"status-service/internal/usecases"
	"time"
)


func RunServer(ctx context.Context)  {
	repo := infile.NewFileRepository("data/storage.txt")
	checker := httpchecker.NewHttpChecker(3 * time.Second)

	createService := usecases.NewCreateService(repo,checker)
	getService := usecases.NewGetService(repo)

	handler := transporthttp.NewLinkHandler(createService,getService)

	router := transporthttp.NewRouter(handler)

	server := &http.Server{
		Addr: ":8080",
		Handler: router,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(ctx, 5 * time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	server.ListenAndServe()
}