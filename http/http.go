package http

import (
	"reflect"

	"github.com/moronimotta/forgeDB/crud"
	"github.com/moronimotta/forgeDB/db"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	engine    *gin.Engine
	repo      crud.Repo
	basePath  string
	endpoints []*gin.RouterGroup
}

func NewHTTPHandler(db db.Database, basePath string) *HTTPHandler {
	return &HTTPHandler{
		repo:     *crud.NewRepo(db),
		engine:   gin.Default(),
		basePath: basePath,
	}
}

func (h *HTTPHandler) InitServer(port string) error {
	return h.engine.Run(port)
}

func (h *HTTPHandler) NewEndpoint(path string, entity interface{}) *gin.RouterGroup {
	entityType := reflect.TypeOf(entity)

	group := h.engine.Group(h.basePath + path)

	group.GET("/", func(c *gin.Context) {
		sliceType := reflect.SliceOf(entityType)
		entities := reflect.New(sliceType).Interface()

		if err := h.repo.GetAll(entities); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, entities)
	})

	group.POST("/", func(c *gin.Context) {
		newEntity := reflect.New(entityType).Interface()

		if err := c.ShouldBindJSON(newEntity); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if err := h.repo.Create(newEntity); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, newEntity)
	})

	group.PUT("/:id", func(c *gin.Context) {
		newEntity := reflect.New(entityType).Interface()

		if err := c.ShouldBindJSON(newEntity); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if err := h.repo.Update(newEntity); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, newEntity)
	})

	group.DELETE("/:id", func(c *gin.Context) {
		id := c.Param("id")

		if err := h.repo.Delete(reflect.New(entityType).Interface(), id); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(204, nil)
	})

	group.GET("/:id", func(c *gin.Context) {
		id := c.Param("id")

		if err := h.repo.Get(reflect.New(entityType).Interface(), id); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, reflect.New(entityType).Interface())
	})

	h.endpoints = append(h.endpoints, group)

	return group
}

func (h *HTTPHandler) AddCustomEndpoint(group *gin.RouterGroup, method string, relativePath string, handler gin.HandlerFunc) {
	// recieves a custom function to call and then if needs to do something in db call one of the methods

	switch method {
	case "GET":
		group.GET(relativePath, handler)
	case "POST":
		group.POST(relativePath, handler)
	case "PUT":
		group.PUT(relativePath, handler)
	case "DELETE":
		group.DELETE(relativePath, handler)
	}
}
