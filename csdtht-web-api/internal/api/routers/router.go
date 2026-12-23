package routers

import (
	"net/http"

	"csdtht/internal/api/controllers"
	"csdtht/internal/pkg/auth"
)

func Setup(
	am *auth.Manager,
	authCtrl *controllers.AuthController,
	contentCtrl *controllers.ContentController,
	frontendCtrl *controllers.FrontendController,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", contentCtrl.Health)
	mux.HandleFunc("GET /api/content", contentCtrl.GetContent)

	mux.HandleFunc("POST /api/auth/login", authCtrl.Login)
	mux.HandleFunc("POST /api/auth/logout", authCtrl.Logout)
	mux.HandleFunc("GET /api/auth/me", authCtrl.Me)

	mux.HandleFunc("PUT /api/admin/content", am.RequireAuth(contentCtrl.UpdateContent))
	mux.HandleFunc("POST /api/admin/banner", am.RequireAuth(contentCtrl.UploadBanner))
	mux.HandleFunc("DELETE /api/admin/banner", am.RequireAuth(contentCtrl.DeleteBanner))
	mux.HandleFunc("POST /api/admin/images", am.RequireAuth(contentCtrl.UploadImage))
	mux.HandleFunc("DELETE /api/admin/images/{id}", am.RequireAuth(contentCtrl.DeleteImage))

	mux.HandleFunc("GET /uploads/{filename}", contentCtrl.ServeUpload)
	mux.HandleFunc("/", frontendCtrl.Serve)

	return mux
}
