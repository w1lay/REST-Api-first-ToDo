package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/w1lay/Simple-URL-Shortener/pkg/service"
)

type Handler struct {
	servises *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{servises: services}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up")
		auth.POST("/sign-in")
	}

	api := router.Group("/api")
	{
		lists := api.Group("/lists")
		{
			lists.POST("/", h.createList)
			lists.GET("/", h.getAllLists)
			lists.GET("/:id", h.getListById)
			lists.PUT("/:id", h.updateList)
			lists.DELETE("/:id", h.deleteList)

			items := lists.Group(":id/items")
			{
				items.POST("/", h.createItem)
				lists.GET("/", h.getAllItems)
				lists.GET("/:item_id", h.getItemById)
				lists.PUT("/:item_id", h.updateItem)
				lists.DELETE("/:item_id", h.deleteItem)
			}
		}
	}
	return router
}
