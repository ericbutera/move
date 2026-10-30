package api

import (
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

func registerUploadRoutes(server *echo.Echo, service UploadService, authentication *auth.Service) {
	handler := &uploadHandler{service: service, authentication: authentication}
	group := server.Group(apiPrefix, requireBearer(authentication))
	upload := handler.upload()
	group.POST("/uploads", upload)
	group.POST("/uploads/", upload)
	group.PATCH("/uploads/:id", upload)
	group.HEAD("/uploads/:id", upload)
	group.POST("/uploads/:id/import", handler.submit())
	group.GET("/uploads/:id/import", handler.status())
	group.GET("/activities", handler.activities())
}
