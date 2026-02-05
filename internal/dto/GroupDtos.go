package dto

type CreateGroupRequest struct {
	Name string `json:"name" binding:"required"`
}

type GroupUserResponse struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type SingleGroupResponse struct {
	ID        uint                `json:"id"`
	Name      string              `json:"name"`
	Users     []GroupUserResponse `json:"users"`
	CreatedAt string              `json:"created_at"`
}

type AllGroupsResponse struct {
	Groups []SingleGroupResponse `json:"groups"`
}

type AddGroupMemberRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}

type GroupMemberResponse struct {
	GroupID uint `json:"group_id"`
	UserID  uint `json:"user_id"`
}
