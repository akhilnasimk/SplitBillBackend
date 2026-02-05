package controllers

import (
	"net/http"
	"strconv"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/services"
	"github.com/gin-gonic/gin"
)

type GroupMemberController struct {
	service services.GroupMemberService
}

func NewGroupMemberController(service services.GroupMemberService) *GroupMemberController {
	return &GroupMemberController{service: service}
}

func (gc *GroupMemberController) AddUserToGroup(c *gin.Context) {
	groupIDParam := c.Param("groupId")

	groupID, err := strconv.ParseUint(groupIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group id"})
		return
	}

	var req dto.AddGroupMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := gc.service.AddUserToGroup(uint(groupID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (gc *GroupMemberController) RemoveUserFromGroup(c *gin.Context) {
	groupIDParam := c.Param("groupId")
	userIDParam := c.Param("userId")

	groupID, err1 := strconv.ParseUint(groupIDParam, 10, 64)
	userID, err2 := strconv.ParseUint(userIDParam, 10, 64)

	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := gc.service.RemoveUserFromGroup(uint(groupID), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user removed from group"})
}
