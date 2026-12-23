package api

import (
	"log"
	"net/http"
	"time"

	"csdtht/internal/api/controllers"
	"csdtht/internal/api/middlewares"
	"csdtht/internal/api/routers"
	"csdtht/internal/pkg/auth"
	"csdtht/internal/pkg/config"
	"csdtht/internal/pkg/store"
)

func Run() {
	cfg := config.Load()

	if cfg.AdminPassword == "" {
		log.Println("[CẢNH BÁO] Biến môi trường ADMIN_PASSWORD chưa được thiết lập! Trang /admin sẽ không thể đăng nhập cho đến khi bạn cấu hình ADMIN_PASSWORD.")
	}

	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("Không thể khởi tạo kho dữ liệu: %v", err)
	}

	am := auth.New(cfg.AdminPassword, cfg.SessionSecret)
	authCtrl := controllers.NewAuthController(am)
	contentCtrl := controllers.NewContentController(st)
	frontendCtrl := controllers.NewFrontendController(st, cfg.StaticDir)

	mux := routers.Setup(am, authCtrl, contentCtrl, frontendCtrl)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middlewares.SecurityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server đang chạy tại http://localhost:%s (data=%s, static=%s)", cfg.Port, cfg.DataDir, cfg.StaticDir)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Lỗi server: %v", err)
	}
}
