package controllers

import (
	"net/http"
	"strconv"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/services"
	"github.com/gin-gonic/gin"
)

type GroupController struct {
	groupService services.GroupService
}

func NewGroupController(groupService services.GroupService) *GroupController {
	return &GroupController{groupService: groupService}
}

func (gc *GroupController) CreateGroup(c *gin.Context) {
	var req dto.CreateGroupRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	group, err := gc.groupService.CreateGroup(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, group)
}

func (gc *GroupController) GetAllGroups(c *gin.Context) {
	groups, err := gc.groupService.GetAllGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, groups)
}

func (gc *GroupController) GetGroupByID(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group id"})
		return
	}

	group, err := gc.groupService.GetGroupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, group)
}
